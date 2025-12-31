package kafka

import (
	"encoding/json"
	
	"math/rand"
	"producer/model"
	"time"

	"github.com/confluentinc/confluent-kafka-go/kafka"
	
	
)

type Producer struct{
	KafkaProducer *kafka.Producer
	Topic          string

}

func NewProducer(broker,topic string)(*Producer,error){
	p,err:=kafka.NewProducer(&kafka.ConfigMap{"bootstrap.servers": broker})

	if err!=nil{
		return nil,err
	}
	return &Producer{
		KafkaProducer: p,
		Topic: topic,
	},nil



}



func (p *Producer) ProduceCustomer() error{
	customer:=generateRandomCustomer()
	data,err:=json.Marshal(customer)
	if err!=nil{
		return err
	}
	return p.KafkaProducer.Produce(&kafka.Message{
		TopicPartition: kafka.TopicPartition{Topic: &p.Topic, Partition: int32(kafka.PartitionAny)},
		Value:          data,
	}, nil)
}


func generateRandomCustomer() model.Customer{
	names:=[]string{"ALICE","BOB","CHARLIE","DIANA"}
	rand.Seed(time.Now().UnixNano())
	name:=names[rand.Intn(len(names))]
	return model.Customer{
		Name: name,
		Email: name + "@xyz.com",
		PhoneNumber: "+91879514"+ randomDigits(4),
		Address: "123 Main Street",
	}
}

func randomDigits(n int) string{
	digits:= ""
	for i:=0; i<n;i++{
		digits+=string('0'+rand.Intn(10))

	}
	return digits
}