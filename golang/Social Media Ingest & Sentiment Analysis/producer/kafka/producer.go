package kafka

import (
	"fmt"
	ckafka "github.com/confluentinc/confluent-kafka-go/kafka"
)

type Producer struct {
	p *ckafka.Producer
}

func NewProducer(broker string) *Producer {
	p, err := ckafka.NewProducer(&ckafka.ConfigMap{"bootstrap.servers": broker})
	if err != nil {
		panic(err)
	}
	return &Producer{p: p}
}

func (p *Producer) Send(topic, value string) {
	err := p.p.Produce(&ckafka.Message{
		TopicPartition: ckafka.TopicPartition{Topic: &topic, Partition: int32(ckafka.PartitionAny)},
		Value:          []byte(value),
	}, nil)
	if err != nil {
		fmt.Println("Kafka produce error:", err)
	}
}

func (p *Producer) Close() {
	p.p.Close()
}
