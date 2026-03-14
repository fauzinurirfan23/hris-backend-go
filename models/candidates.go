package models

import "time"

type Candidate struct {
	ID            uint      `gorm:"primaryKey" json:"id"`
	Name          string    `json:"name"`
	Email         string    `json:"email"`
	Phone         string    `json:"phone"`
	CVURL         string    `json:"cv_url"`
	JobPositionID uint      `json:"job_position_id"`
	Status        string    `gorm:"default:applied" json:"status"`
	CreatedAt     time.Time `json:"created_at"`
}
