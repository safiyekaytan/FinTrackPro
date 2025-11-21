package main

import "time"

type User struct {
	ID           int64     `db:"Id" json:"id"`
	FullName     string    `db:"FullName" json:"full_name"`
	Email        string    `db:"Email" json:"email"`
	PasswordHash string    `db:"PasswordHash" json:"-"`
	CreatedAt    time.Time `db:"CreatedAt" json:"created_at"`
}

type Category struct {
	ID     int64  `db:"Id" json:"id"`
	UserId int64  `db:"UserId" json:"user_id"`
	Name   string `db:"Name" json:"name"`
}

type Expense struct {
	ID         int64     `db:"Id" json:"id"`
	UserId     int64     `db:"UserId" json:"user_id"`
	CategoryId int64     `db:"CategoryId" json:"category_id"`
	Amount     float64   `db:"Amount" json:"amount"`
	Note       string    `db:"Note" json:"note"`
	CreatedAt  time.Time `db:"CreatedAt" json:"created_at"`
}
