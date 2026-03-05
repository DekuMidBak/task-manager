package models

import "time"

type Users struct {
	Id        int       `json:"Id"`
	Username  string    `json:"username"`
	Role      string    `json:"role"`
	CreatedAt time.Time `json:"created_at"`
}

type Tasks struct {
	Id        int       `json:"id"`
	Title     string    `json:"title"`
	UserId    int       `json:"user_id"`
	CreatedAt time.Time `json:"created_at"`
}
