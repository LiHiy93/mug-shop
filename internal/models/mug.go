package models

import "time"

type MugImage struct {
	ID        uint64
	MugID     uint64
	ImagePath string
	SortOrder uint64
	CreatedAt time.Time
}

type Mug struct {
	ID          uint64
	Title       string
	Price       float64
	Description string
	ImagePath   string
	IsActive    bool
	CreatedAt   time.Time
	UpdatedAt   time.Time
	Images      []MugImage
}
