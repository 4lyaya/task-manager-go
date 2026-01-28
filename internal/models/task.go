package models

import "time"

type Task struct {
	ID        uint      `gorm:"primaryKey"`
	Title     string
	UserID    uint
	CreatedAt time.Time
}
