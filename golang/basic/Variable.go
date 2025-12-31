package main

import "fmt"

//global variable
var name= "foo"

var firstName string="foo"

//assign default value (string is empty string) (int default value 0)
var lastName string 


//or

var (
	name1 ="foo"
	firstName1="Foo"
	lastName1 string
)

const (
	version=1
)
const ver=1
func main_var(){
	//local variable
   //version =1 this version already need to assign 

   version:=1 //infer automatic infer the type (int)
   otherVersion:= 10.1 //infer float32 a float64

   fmt.Println(version,otherVersion);

   //const variable
   const a int=2
}

