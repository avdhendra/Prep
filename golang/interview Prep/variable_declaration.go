package main
import "fmt"



func VariableDeclaration(){
	var name string ="JOHN"
	var age int
	var isActive bool

	fmt.Println(name,age,isActive)

	name1:="Bob"  // Automatically inferred as a string
	age2:= 25
	isCool:=true
	fmt.Println("name",name1,"age",age2,"isCool",isCool)

	//cannot use inferred type in outside of function
	

}