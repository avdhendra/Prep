package repository

import (
	"context"
	"fmt"
	"os"
	"time"

	"github.com/jackc/pgx/v5"
)

type Post struct {
	ID        int
	Platform  string
	Content   string
	Sentiment string
	Timestamp time.Time
}

type PostRepository interface {
	Insert(post Post) error
	Query(platform, sentiment string, since time.Time) ([]Post, error)
}

type PostgresRepository struct {
	db *pgx.Conn
}

func NewPostgresRepository() PostRepository {
	dsn := os.Getenv("POSTGRES_DSN")
	if dsn == "" {
		dsn = "postgres://smuser:smpassword@localhost:5432/socialmedia?sslmode=disable"
	}
	db, err := pgx.Connect(context.Background(), dsn)
	if err != nil {
		panic(err)
	}
	return &PostgresRepository{db: db}
}

func (r *PostgresRepository) Insert(post Post) error {
	_, err := r.db.Exec(context.Background(),
		"INSERT INTO posts (platform, content, sentiment, timestamp) VALUES ($1, $2, $3, $4)",
		post.Platform, post.Content, post.Sentiment, post.Timestamp)
	return err
}

func (r *PostgresRepository) Query(platform, sentiment string, since time.Time) ([]Post, error) {
	query := "SELECT id, platform, content, sentiment, timestamp FROM posts WHERE 1=1"
	args := []interface{}{}
	idx := 1
	if platform != "" {
		query += fmt.Sprintf(" AND platform = $%d", idx)
		args = append(args, platform)
		idx++
	}
	if sentiment != "" {
		query += fmt.Sprintf(" AND sentiment = $%d", idx)
		args = append(args, sentiment)
		idx++
	}
	if !since.IsZero() {
		query += fmt.Sprintf(" AND timestamp >= $%d", idx)
		args = append(args, since)
	}
	rows, err := r.db.Query(context.Background(), query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var posts []Post
	for rows.Next() {
		var p Post
		if err := rows.Scan(&p.ID, &p.Platform, &p.Content, &p.Sentiment, &p.Timestamp); err != nil {
			continue
		}
		posts = append(posts, p)
	}
	return posts, nil
}