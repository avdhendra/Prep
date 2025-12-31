package main

import "fmt"

/*
Builting and custom types

*/

//General types

var (
	floatVar32 float32 = 0.1
	floatVar64 float64 = 0.1 // always use float64
	name2      string  = "F00"
	intVar32   int32   = 1
	intVar64   int64   = 484848
	uintVar    uint    = 1
	uint32Var  uint32  = 10
	uint64Var  uint64  = 10000
	uint8Var   uint8   = 0x1
	byteVar    byte    = 0x2
	runVar     rune    = 'a' //rune and string are different '' and ""
)

//structs
type Player struct {
	name        string // default value assign
	health      int    //default value assign
	attackPower float64
}

//function
func getHealth(player Player) int {
	return player.health
}

//use function inside struct

func (player Player) getHealth() int {
	return player.health
}

//custom type
type weapon string

//uint8 and byte are same
func value() {
	player := Player{}                          //empty struct assign
	fmt.Printf("this is the player:%v", player) //v stands for verbose for integer %d

	player1 := Player{
		name:        "Captain Jack",
		health:      10,
		attackPower: 45.1,
	}
	fmt.Printf("this is the player :%+v\n", player1)
	//+v print is full format
	//v print without full format

	fmt.Printf("health : %d\n", getHealth(player))
	fmt.Printf("heath:  %d\n", player.getHealth())

	//Maps
	//users:=map[string]int{}// empty map

	users := make(map[string]int) // above and this are same

	users2 := map[string]int{
		"ad": 58,
	}

	users2["fo"] = 10

	//what if key is not exists in the map

	age, ok := users2["back"]
	if !ok {
		fmt.Printf("back is not present in the map")
	}
	fmt.Println("ages", age)

	//delete only for map

	delete(users, "foo")

	for k, v := range users {
		fmt.Printf("the key %s and the value is %d", k, v)
	}

	//slices slice can increase but array wont

	numbers := []int{1, 2, 3, 4}     //slice or int //empty slice
	otherNumbers := make([]int, 100) //empty slice with size 100

	//append

	numbers = append(numbers, 1)

	//array
	numn := [2]int{}

	fmt.Println(otherNumbers,numn)

}
