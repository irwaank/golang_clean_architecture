package domain

import "context"

// Entity
type Post struct {
	UserID int    `json:"userId"`
	ID     int    `json:"id"`
	Title  string `json:"title"`
	Body   string `json:"body"`
}

// Contract
type PostRepository interface {
	FetchAll(ctx context.Context) ([]Post, error)
}