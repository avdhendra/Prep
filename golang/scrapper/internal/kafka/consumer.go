package kafka

import (
	"github.com/confluentinc/confluent-kafka-go/v2/kafka"
)

// Consumer defines the interface for consuming messages.
type Consumer interface {
	Consume(topics []string, handler func(key, value []byte) error) error
	Close()
}

// KafkaConsumer is a concrete implementation of Consumer.
type KafkaConsumer struct {
	consumer *kafka.Consumer
}

func NewKafkaConsumer(brokers, groupID string) (*KafkaConsumer, error) {
	c, err := kafka.NewConsumer(&kafka.ConfigMap{
		"bootstrap.servers": brokers,
		"group.id":          groupID,
		"auto.offset.reset": "earliest",
	})
	if err != nil {
		return nil, err
	}
	return &KafkaConsumer{consumer: c}, nil
}

func (kc *KafkaConsumer) Consume(topics []string, handler func(key, value []byte) error) error {
	err := kc.consumer.SubscribeTopics(topics, nil)
	if err != nil {
		return err
	}
	for {
		msg, err := kc.consumer.ReadMessage(-1)
		if err != nil {
			continue
		}
		handler(msg.Key, msg.Value)
	}
}

func (kc *KafkaConsumer) Close() {
	kc.consumer.Close()
}
