package models

import "time"

type CartItem struct {
	ID             uint64
	UserID         uint64
	MugID          uint64
	Quantity       uint64
	MugTitle       string
	MugPrice       float64
	MugDescription string
	MugImagePath   string
	CreatedAt      time.Time
	UpdatedAt      time.Time
}
