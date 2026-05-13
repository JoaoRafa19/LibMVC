package models

import "time"

type Book struct {
	ID        int64     `json:"id"`
	Title     string    `json:"title" binding:"required,min=5,max=200"`
	Author    string    `json:"author"`
	Quantity  int       `json:"quantity" binding:"min=1"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}
