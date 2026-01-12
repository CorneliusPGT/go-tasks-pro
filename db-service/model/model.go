package model

import "time"

type Task struct {
	ID        int       `json:"id"`
	Name      string    `json:"name"`
	UserId    string    `json:"-"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type User struct {
	ID       int    `json:"id"`
	Login    string `json:"login"`
	Password string `json:"password"`
}
