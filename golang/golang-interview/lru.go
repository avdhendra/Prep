package main

import "container/list"

type entry struct {
	key int
	val int
}

type LRU struct {
	capacity int
	ll       *list.List
	cache    map[int]*list.Element
}

func NewLRU(capacity int) *LRU{
	if capacity <=0{
		panic("capacity must be > 0")
	}
	return &LRU{
		capacity: capacity,
		ll: list.New(),
		cache: make(map[int]*list.Element),
	}
}


func (l *LRU) Get(key int) (int, bool) {
	if ele,ok:=l.cache[key];ok{
		l.ll.MoveToFront(ele)
		return ele.Value.(entry).val,true
	}
	return 0,false
}

func (l *LRU) Put(key int, val int) {
	if ele,ok:=l.cache[key];ok{
		ele.Value=entry{key,val}
		l.ll.MoveToFront(ele)
		return
	}
	el:= l.ll.PushFront(entry{key,val})
	l.cache[key]=el

	if l.ll.len()>l.capacity{
		lru:=l.ll.Back()
		if lru!=nil{
			ev:=lru.Value.(entry)
			delete(l.cache,ev.key)
			l.ll.Remove(lru)
		}
	}
}

