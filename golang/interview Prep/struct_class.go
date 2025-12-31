/*
Feature	                                            Go Struct 🏗	                                                         Class (in OOP languages like Java, C++) 🎓
Definition	                                        A collection of fields (data)	                                               A blueprint for objects containing fields & methods
Encapsulation	                                    No built-in private/protected access modifiers (uses naming conventions)	Supports private, protected, and public access modifiers
Inheritance	                                        ❌ Not supported (uses composition instead)	                                ✅ Supports inheritance (parent-child class relationships)
Methods	                                            ✅ Can define methods on structs	                                             ✅ Can define methods in a class
Constructors	                                    ❌ No built-in constructor (uses functions to initialize)	                 ✅ Supports constructors (like __init__ in Python, constructors in Java)
Memory Allocation	                                 Can be allocated on the stack or heap	                                    Usually allocated on the heap
Polymorphism	                                     ✅ Achieved via interfaces	                                                 ✅ Achieved via inheritance and method overriding
Default Values	                                      Fields get default zero-values (0, false, "", nil)	                        Fields get default values (depends on language)
*/


package main

import "fmt"

type Person struct{
	Name string
	Age int
}
func (p Person) Greet(){
	fmt.Println("Hello, my name is ",p.Name)
	fmt.Printf("h ello %s",p.Name)
}
func struct_main(){
	person:=Person{
		Name: "Avdhendra",
		Age: 10,
	}
	person.Greet()
}



//composition

type Animal struct{
	Name string
}

func (a Animal) Speak(){
	fmt.Println(a.Name,"make a sound")

}

/*
Use Case	                                   Use Structs (Go)	Use Classes (OOP languages)
Lightweight data storage	✅ Best choice	❌ Overhead of class instances
Encapsulation	✅ Via capitalized/unexported fields	✅ Built-in (private, public)
Inheritance required?	❌ Use composition instead	✅ Supports class inheritance
Performance-critical code	✅ Faster (stack allocation possible)	❌ Usually heap-allocated
Polymorphism?	✅ Via interfaces	✅ Via inheritance & interfaces
*/

type Dog struct{
	Animal //embedded struct
	Breed string
}

func Composition_Go(){
	d:=Dog{
		Animal: Animal{
			Name: "Buddy",
		},
		Breed: "Golden retriever",
	}
	d.Speak()
}

/*
Scenario	Use Structs (Go) ✅	Use Classes (OOP) 🎓
Microservices & Cloud ☁️	✅ Preferred (lightweight, efficient)	❌ More overhead
High-performance apps 🚀	✅ Structs are stack-allocated	❌ Classes are often heap-allocated
Simple Data Models 📊	✅ Ideal for storing structured data	❌ Overkill for simple records
Complex Business Logic 🔄	❌ Not ideal, lacks OOP features	✅ Best for large applications
Polymorphism-heavy code	✅ Achieved via interfaces	✅ Achieved via inheritance
*/

/*
Performance Efficiency 🚀

Structs can be stack-allocated, reducing garbage collection pressure.

Memory footprint is lower than heap-allocated class instances.
*/