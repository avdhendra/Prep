package store

import (
	"context"
	"database/sql"
	
)

type Storage struct {
	Users interface {
		GetUsers(context.Context, PaginatedUserQuery) ([]Users,int, error)
	}
}



func NewStorage(db *sql.DB) Storage {
	return Storage{
		Users: &UserStore{db},
	}
}
