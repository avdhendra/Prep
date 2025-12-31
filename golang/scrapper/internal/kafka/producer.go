package kafka

import (
	"github.com/confluentinc/confluent-kafka-go/v2/kafka"
)

// Producer defines the interface for producing messages.
type Producer interface {
	Produce(topic string, key, value []byte) error
	Close()
}

// KafkaProducer is a concrete implementation of Producer.
type KafkaProducer struct {
	producer *kafka.Producer
}

func NewKafkaProducer(brokers string) (*KafkaProducer, error) {
	p, err := kafka.NewProducer(&kafka.ConfigMap{"bootstrap.servers": brokers})
	if err != nil {
		return nil, err
	}
	return &KafkaProducer{producer: p}, nil
}

func (kp *KafkaProducer) Produce(topic string, key, value []byte) error {
	return kp.producer.Produce(&kafka.Message{
		TopicPartition: kafka.TopicPartition{Topic: &topic, Partition: kafka.PartitionAny},
		Key:            key,
		Value:          value,
	}, nil)
}

func (kp *KafkaProducer) Close() {
	kp.producer.Close()
}
