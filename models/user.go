package models

import "time"

type User struct {
	ID        uint   `gorm:"primaryKey"`
	Email     string `gorm:"unique;not null"`
	Password  string `json:"-" gorm:"not null"`
	Role      string `gorm:"type:varchar(20);check:role IN ('admin','employee');not null"`
	CreatedAt time.Time
}
