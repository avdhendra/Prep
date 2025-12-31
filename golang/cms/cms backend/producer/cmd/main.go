package main

import (
	"log"
	"time"
	"producer/kafka"
)


func main(){
	producer,err:=kafka.NewProducer("kafka:9092","customers")
	if err!=nil{
		log.Fatalf("Failed to create producer: %v",err)
	}
	defer producer.KafkaProducer.Close()

	log.Println("Kafka producer started ...")
	for{
		err:=producer.ProduceCustomer()

		if err!=nil{
			log.Printf("Error producing message: %v",err)
		}
		//Every 5 Second produce message
		time.Sleep(5*time.Second)
	}
}