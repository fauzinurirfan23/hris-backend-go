package models

import "time"

type Attendance struct {
	ID             uint      `gorm:"primaryKey"`
	UserID         uint      `gorm:"not null;index;uniqueIndex:idx_user_date"`
	User           User      `gorm:"foreignKey:UserID"`
	AttendanceDate time.Time `gorm:"type:date;not null;uniqueIndex:idx_user_date"`
	CheckIn        time.Time
	CheckOut       *time.Time
	WorkHours      float64 `gorm:"type:double precision"`
	IsLate         bool
	Status         string `gorm:"type:varchar(20);default:'PRESENT'"`
	CreatedAt      time.Time
}
