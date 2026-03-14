package models

import "time"

type JobPosition struct {
	ID          uint `gorm:"primaryKey"`
	Title       string
	Department  string
	Description string
	Status      string `gorm:"default:open"` // open / closed
	CreatedAt   time.Time
}
