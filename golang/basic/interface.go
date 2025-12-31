package main

import "fmt"

//# 6 interface

type Storer interface{
    GetAll()([]int,error)
    Put(int) error
}

type PostgresNumberStore struct{

}

func (m PostgresNumberStore) GetAll()([] int,error){
    return []int{1,2,3},nil
}

func (m PostgresNumberStore) Put(number int)error{
    fmt.Println("store the number")
    return nil
}


type MongoDBNumberStore struct{

}

// this function part of mongodbNumberStore struct
func (m MongoDBNumberStore) GetAll()([] int,error){
    return []int{1,2,3},nil
}

func (m MongoDBNumberStore) Put(number int)error{
    fmt.Println("store the number")
    return nil
}

type ApiServer struct{
    number Storer
}

func interface_value(){
  apiServer:=ApiServer{
    number: MongoDBNumberStore{},
  }
  number,err:=apiServer.number.GetAll()

  if err!=nil{
    panic(err)
  }
  fmt.Println(number)
}

//define function functionality in struct


/*
func fetch(url []string){

ch:=make(chan string)

for _ ,item:=range url{
  go func(){
  ch<-item
  }()
}
  ch->item
}

*/