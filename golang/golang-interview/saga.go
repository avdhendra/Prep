package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"math"
	"math/rand"
	"sync"
	"time"
)

type StepAction func(ctx context.Context, data *SagaData) error
type StepComp   func(ctx context.Context, data *SagaData) error

type Step struct{
	Name string
	Do   StepAction
	Compensate StepComp
	MaxRetries int
	Timeout time.Duration

}

type Saga  struct{
	ID  string
	Steps []Step

	completed []int
	store  SagaStore
}

type SagaData struct{
	V map[string]any
	SagaID string
}

type SagaState struct{
	SagaID  string
	Completed []int
	Data      map[string]any
}


type SagaStore interface{
	Save(state SagaState) error
	Load(id string)(SagaState,bool,error)
}
type InMemoryStore struct{
	mu sync.Mutex
	data map[string]SagaState
}


func NewInMemoryStore()*InMemoryStore{
	return &InMemoryStore{
         data: make(map[string]SagaState),
	}
}

func (s *InMemoryStore) Save(state SagaState) error{
	s.mu.Lock()
	defer s.mu.Unlock()
	cp:=SagaState{
		SagaID: state.SagaID,
		Completed: append([]int(nil),state.Completed...),
		Data: mapCopy(state.Data),
	}
	s.data[state.SagaID]=cp
	return nil
}

func (s *InMemoryStore) Load(id string)(SagaState,bool,error){
	s.mu.Lock()
	defer s.mu.Unlock()
	st,ok:=s.data[id]
	if !ok{
		return SagaState{},false,nil
	}
	return SagaState{
		SagaID: st.SagaID,
		Completed: append([]int(nil),st.Completed...),
		Data: mapCopy(st.Data),
	},true,nil

}

func mapCopy(m map[string]any)map[string]any{
	if m==nil{
		return nil
	}
	out:=make(map[string]any,len(m))
	for k,v:=range m{
		out[k]=v
	}
	return out
}



func (s *Saga) Run(ctx context.Context,data *SagaData)error{
	if s.store!=nil{
		if st,ok,_:=s.store.Load(s.ID);ok{
			s.completed=st.Completed
			data.V=mapCopy(st.Data)
			log.Printf("Resuming saga %s from store, completed steps: %v",s.ID,s.completed)
		}
	}
	startIdx:=0
	if n:=len(s.completed);n>0{
		startIdx=s.completed[n-1]+1
	}
	for i:=startIdx;i<len(s.Steps);i++{
		step:=s.Steps[i]
		log.Printf("[saga:%s]Starting step %d: %s",s.ID,i,step.Name)
		err:=runWithPolicy(ctx,step,data)
		if err!=nil{
			log.Printf("[saga:%s]Step %d (%s) failed: %v",s.ID,i,step.Name,err)
			compErr:=s.compensate(ctx,i-1,data)
			if compErr!=nil{
			return fmt.Errorf("saga failed at step %q and compensation failed: %w; compErr=%v", step.Name, err, compErr)
			}
			return fmt.Errorf("saga failed at step %q: %w", step.Name, err)
		}
		s.completed=append(s.completed,i)
		if s.store!=nil{
			_=s.store.Save(SagaState{
				SagaID: s.ID,
				Completed: s.completed,
				Data:data.V})
		}
		log.Printf("[saga:%s]Step %d (%s) completed",s.ID,i,step.Name)
	}
	log.Printf("[saga:%s]All steps completed successfully",s.ID)
	return nil
}

func runWithPolicy(ctx context.Context,step Step,data *SagaData)error{
	maxRetries:=step.MaxRetries
	if maxRetries<0{
		maxRetries=0
	}
	timeout:=step.Timeout
	if timeout<=0{
		timeout=5*time.Second
	}
	var lastErr error
	for attempt:=0;attempt<=maxRetries;attempt++{
		attemptCtx, cancel:=context.WithTimeout(ctx,timeout)
		lastErr=step.Do(attemptCtx,data)
		cancel()
		if lastErr==nil{
			return nil
		}
		backoff:=backoffFor(attempt)
		log.Printf("[step:%s] attempt=%d failed: %v; backing off %v", step.Name, attempt+1, lastErr, backoff)
		time.Sleep(backoff)
	}
	return lastErr
}

func backoffFor(attempt int) time.Duration {
	// simple exponential backoff with jitter
	base := 100 * time.Millisecond
	pow := math.Pow(2, float64(attempt))
	jitter := time.Duration(rand.Intn(100)) * time.Millisecond
	return time.Duration(pow)*base + jitter
}


func (s *Saga) compensate(ctx context.Context,lastCompletedIdx int,data *SagaData)error{
	for j:=lastCompletedIdx;j>=0;j--{
		step:=s.Steps[j]
		if step.Compensate==nil{
			log.Printf("[saga:%s]No compensation defined for step %d (%s), skipping",s.ID,j,step.Name)
			continue
		}
		log.Printf("[saga:%s]Compensating step %d: %s",s.ID,j,step.Name)
		cctx,cancel:=context.WithTimeout(ctx,5*time.Second)
		err:=step.Compensate(cctx,data)
		cancel()
		if err!=nil{
			log.Printf("[saga:%s]Compensation for step %d (%s) failed: %v",s.ID,j,step.Name,err)
			return err
		}
	}
	return nil
}


type OrderService struct{
	mu sync.Mutex
	orders map[string]string // orderID -> status
}

func NewOrderService()*OrderService{
	return &OrderService{
		orders: make(map[string]string),
	}
}

func (o *OrderService) Create(ctx context.Context,orderID,sagaID string) error{
	o.mu.Lock()
	defer o.mu.Unlock()
	if _,exists:=o.orders[orderID];exists{
		return nil
	}
	o.orders[orderID]="PENDING"
	return nil
}

func (o *OrderService) Confirm(ctx context.Context,orderID string) error{
	o.mu.Lock()
	defer o.mu.Unlock()
	if _,ok:=o.orders[orderID];!ok{
		return errors.New("order missing")
	}
	o.orders[orderID]="CONFIRMED"
	return nil
}


func (o *OrderService) Cancel(ctx context.Context,orderID string) error{
	o.mu.Lock()
	defer o.mu.Unlock()
	if _,ok:=o.orders[orderID];!ok{
		return nil
	}
	o.orders[orderID]="CANCELED"
	return nil
}

type PaymentService struct{
	mu sync.Mutex
	holds map[string]int // paymentID -> amount //sagaID -> amount (simulating idempotency by sagaID)
	failOnce bool
}

func NewPaymentService()*PaymentService{
	return &PaymentService{
		holds: make(map[string]int),
	}
}
func (p *PaymentService) Reserve(ctx context.Context,sagaID string,amount int) error{
	p.mu.Lock()
	defer p.mu.Unlock()
	if _,exists:=p.holds[sagaID];exists{
		return nil // idempotent
	}
	if p.failOnce{
		p.failOnce=false
		return errors.New("payment gateway timeout")
	}
	p.holds[sagaID]=amount
	return nil
}


func (p *PaymentService) Release(ctx context.Context,sagaID string) error{
	p.mu.Lock()
	defer p.mu.Unlock()
	delete(p.holds,sagaID) // idempotent
	return nil
}


type InventoryService struct{
	mu sync.Mutex
	reserved map[string]map[string]int // reservationID -> itemID -> qty
	capacity map[string]int // itemID -> available qty

}

func NewInventoryService()*InventoryService{
	return &InventoryService{
		reserved: make(map[string]map[string]int),
		capacity: map[string]int{"sku-1": 5, "sku-2": 0},  // sku-2 is out of stock to demo failure
	}
}


func (s *InventoryService) Reserve(ctx context.Context,sagaID,itemID string,qty int) error{
	s.mu.Lock()
	defer s.mu.Unlock()
	if _,exists:=s.reserved[sagaID];!exists{
		s.reserved[sagaID]=make(map[string]int)
	}
	if s.reserved[sagaID][itemID]>=qty{
		return nil // idempotent
	}
	if s.capacity[itemID]<qty{
		return errors.New("insufficient stock")
	}
	s.capacity[itemID]-=qty
	s.reserved[sagaID][itemID]+=qty
	return nil

}

func (s *InventoryService) Release(ctx context.Context,sagaID string,sku string) error{
	s.mu.Lock()
	defer s.mu.Unlock()
	qty:=s.reserved[sagaID][sku]
	if qty==0{
		return nil 
	}
	s.capacity[sku]+=qty
    delete(s.reserved[sagaID],sku)
	return nil	
}

func main() {
	rand.Seed(time.Now().UnixNano())

	// services
	order := NewOrderService()
	pay := NewPaymentService()
	inv := NewInventoryService()

	// saga state
	store := NewInMemoryStore()
	sagaID := "saga-123"
	orderID := "ord-42"

	data := &SagaData{V: map[string]any{
		"orderID": orderID,
		"amount":  100,
		"sku":     "sku-1", // try "sku-2" to force inventory failure
		"qty":     2,
	}, SagaID: sagaID}

	s := &Saga{
		ID:    sagaID,
		store: store,
		Steps: []Step{
			{
				Name:       "CreateOrder",
				MaxRetries: 1, Timeout: 2 * time.Second,
				Do: func(ctx context.Context, d *SagaData) error {
					return order.Create(ctx, d.V["orderID"].(string), d.SagaID)
				},
				Compensate: func(ctx context.Context, d *SagaData) error {
					return order.Cancel(ctx, d.V["orderID"].(string))
				},
			},
			{
				Name:       "ReservePayment",
				MaxRetries: 3, Timeout: 1 * time.Second,
				Do: func(ctx context.Context, d *SagaData) error {
					return pay.Reserve(ctx, d.SagaID, d.V["amount"].(int))
				},
				Compensate: func(ctx context.Context, d *SagaData) error {
					return pay.Release(ctx, d.SagaID)
				},
			},
			{
				Name:       "ReserveInventory",
				MaxRetries: 0, Timeout: 1 * time.Second,
				Do: func(ctx context.Context, d *SagaData) error {
					return inv.Reserve(ctx, d.SagaID, d.V["sku"].(string), d.V["qty"].(int))
				},
				Compensate: func(ctx context.Context, d *SagaData) error {
					return inv.Release(ctx, d.SagaID, d.V["sku"].(string))
				},
			},
			{
				Name:       "ConfirmOrder",
				MaxRetries: 0, Timeout: 1 * time.Second,
				Do: func(ctx context.Context, d *SagaData) error {
					return order.Confirm(ctx, d.V["orderID"].(string))
				},
				Compensate: func(ctx context.Context, d *SagaData) error {
					// if confirmation was visible externally, you might publish a "OrderCanceled" event here.
					return order.Cancel(ctx, d.V["orderID"].(string))
				},
			},
		},
	}

	ctx := context.Background()
	if err := s.Run(ctx, data); err != nil {
		log.Printf("SAGA RESULT: FAILED: %v", err)
	} else {
		log.Printf("SAGA RESULT: SUCCESS")
	}
}