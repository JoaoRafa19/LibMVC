package models

import "time"

type User struct {
	ID        int64     `json:"id"`
	Name      string    `json:"name" binding:"required,min=10,max=200"`
	Email     string    `json:"email" binding:"required,email"`
	CreatedAt time.Time `json:"created_at"`
	UpdateAt  time.Time `json:"update_at"`
}
