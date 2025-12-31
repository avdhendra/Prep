package main

import "fmt"

type Player1 struct {
	HP int
}

func TakeDamage(amount int, player *Player1) {
	fmt.Println("player is taking damage ->", amount)
	player.HP -= amount

}

type Database struct {
	user string
}
type Server1 struct {
	db *Database
}

func (s *Server1) GetUserFromDB() string {
	if s.db == nil {
		return "Database is not initialized"
	}
	return s.db.user
}
func pointer_func() {
	player := &Player1{
		HP: 100,
	}

	TakeDamage(10, player)

	s := &Server1{
		db: &Database{},
	}

	s.GetUserFromDB()

}
