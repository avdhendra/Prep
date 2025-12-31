package store

import (
	"context"
	"database/sql"
)

type Users struct {
	ID          int64  `json:"id"`
	Name        string `json:"name"`
	Email       string `json:"email"`
	PhoneNumber string `json:"phonenumber"`
	CreatedAt   string `json:"created_at"`
}

type UserStore struct {
	db *sql.DB
}


func (u *UserStore) GetUsers(ctx context.Context, query PaginatedUserQuery) ([]Users,int, error) {
	var users []Users

	var totalCount int
	countQuery := `SELECT COUNT(*) FROM customers`
	if err := u.db.QueryRowContext(ctx, countQuery).Scan(&totalCount); err != nil {
		return nil, 0, err
	}

	sqlQuery := `
		SELECT id, name, email, phoneNumber
		FROM customers
		LIMIT $1 OFFSET $2
	`

	rows, err := u.db.QueryContext(ctx, sqlQuery, query.Limit, query.Offset)
	if err != nil {
		return nil,0, err
	}
	defer rows.Close()

	for rows.Next() {
		var user Users
		if err := rows.Scan(&user.ID, &user.Name, &user.Email, &user.PhoneNumber); err != nil {
			return nil,0, err
		}
		users = append(users, user)
	}

	return users,totalCount, nil
}