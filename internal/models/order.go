package models

import "time"

type Order struct {
	ID          uint64
	UserID      uint64
	Status      string
	Comment     string
	CreatedAt   time.Time
	UpdatedAt   time.Time
	ConfirmedAt time.Time
	Items       []OrderItem
}

type OrderItem struct {
	ID            uint64
	OrderID       uint64
	MugID         uint64
	TitleSnapshot string
	PriceSnapshot float64
	Quantity      uint64
}
