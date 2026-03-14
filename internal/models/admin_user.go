package models

import "time"

type AdminUserSummary struct {
	ID             uint64
	Login          string
	Role           string
	CreatedAt      time.Time
	LastActivityAt *time.Time
	CartCount      int64
	OrdersCount    int64
	LastOrderAt    *time.Time
}
