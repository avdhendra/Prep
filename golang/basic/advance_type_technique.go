package main

import "fmt"

//struct embedding

type Entity struct {
	name    string
	id      string
	version string
	posx    int
	posy    int
}

type SpecialEntity struct {
	Entity
	specialField float64
}

func advance_type() {
	// e:=&Entity{
	// 	name:"my entity",
	// 	id:"id 1",
	// 	version:"1.1",
	// 	posx: 1,
	// 	posy: 2,
	// }
	e := SpecialEntity{
		specialField: 828.8,
		Entity: Entity{
			name:    "my entity",
			id:      "id 1",
			version: "1.1",
			posx:    1,
			posy:    2,
		},
	}
	fmt.Println(e)
	fmt.Println(e.name)

	//overriding value
	e.name="value"
}



type Color int
const (
	ColorBlack Color =iota
)

func(c Color) String() string{
	switch c{
	case ColorBlack:
		return "BLUE"
	default :
	panic("Invalid Color")
	}
}