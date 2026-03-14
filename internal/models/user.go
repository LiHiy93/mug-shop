package models

import "time"

type User struct {
	ID             uint64
	Login          string
	PasswordHash   string
	Role           string
	CreatedAt      time.Time
	LastActivityAt *time.Time
}
