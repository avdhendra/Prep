package kafkax

import (
	"context"
	"time"
	ck "github.com/confluentinc/confluent-kafka-go/v2/kafka"
)

func Producer(brokers string) (*ck.Producer, error) {
	return ck.NewProducer(&ck.ConfigMap{"bootstrap.servers": brokers})
}

func Produce(ctx context.Context, p *ck.Producer, topic string, key []byte, val []byte) error {
	delivery := make(chan ck.Event, 1)
	defer close(delivery)
	err := p.Produce(&ck.Message{
		TopicPartition: ck.TopicPartition{Topic:&topic, Partition: ck.PartitionAny},
		Key: key, Value: val,
	}, delivery)
	if err != nil { return err }
	select {
	case <-ctx.Done(): return ctx.Err()
	case ev := <-delivery:
		m := ev.(*ck.Message)
		return m.TopicPartition.Error
	case <-time.After(5*time.Second):
		return context.DeadlineExceeded
	}
}
