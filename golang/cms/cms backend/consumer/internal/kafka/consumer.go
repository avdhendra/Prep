package kafka

import (
	
	"consumer/internal/model"
	
	"encoding/json"
	"log"

	"github.com/confluentinc/confluent-kafka-go/kafka"
)


func StartConsumer(broker,groupID,topic string, store model.Storage) error{
	cons, err:=kafka.NewConsumer(&kafka.ConfigMap{
		"bootstrap.servers":broker,
		"group.id":         groupID,
		"auto.offset.reset": "earliest",
	})

	if err!=nil{
		return err
	}
	defer cons.Close()

	err= cons.SubscribeTopics([]string{topic},nil)
	if err!=nil{
		return err
	}
	log.Println("Kafka consumer started...")
	for{
		msg, err:=cons.ReadMessage(-1)
		if err!=nil{
			log.Printf("Consumer error %v",err)
			continue
		}
		var customer model.Customer

		if err:=json.Unmarshal(msg.Value,&customer); err!=nil{
			log.Printf("Failed to unmarshal message:%v",err)
		    continue
		}

		if err:=store.Customer.InsertCustomer(customer); err!=nil{
			log.Printf("Failed to insert customer: %v",err)
		}else{
			log.Printf("Insert Customer %v",customer.Email)
		}

	}
}