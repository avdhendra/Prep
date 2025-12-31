package kafkax

import ck "github.com/confluentinc/confluent-kafka-go/v2/kafka"

func Consumer(brokers, group string, topics []string) (*ck.Consumer, error) {
	c, err := ck.NewConsumer(&ck.ConfigMap{
		"bootstrap.servers": brokers,
		"group.id": group,
		"auto.offset.reset": "earliest",
	})
	if err != nil { return nil, err }
	if err := c.SubscribeTopics(topics, nil); err != nil { return nil, err }
	return c, nil
}
