package model

import "database/sql"

type Customer struct {
	Name        string `json:"name"`
	Email       string `json:"email"`
	PhoneNumber string `json:"phoneNumber"`
	Address     string `json:"address"`
}

type Storage struct {
	Customer interface {
		InsertCustomer(c Customer) error
	}
}

func NewStorage(db *sql.DB) Storage {
	return Storage{
		Customer: &CustomerStore{db},
	}
}

type CustomerStore struct {
	db *sql.DB
}

func (db *CustomerStore) InsertCustomer(c Customer) error {
	query := `INSERT INTO customers (name, email,phoneNumber,address) VALUES($1, $2, $3, $4)`
	_, err := db.db.Exec(query, c.Name, c.Email, c.PhoneNumber, c.Address)
	return err
}