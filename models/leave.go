package models

import "time"

type Leave struct {
	ID         uint `gorm:"primaryKey"`
	EmployeeID uint
	Employee   User `gorm:"foreignKey:EmployeeID"`

	StartDate time.Time `gorm:"type:date"`
	EndDate   time.Time `gorm:"type:date"`
	Reason    string
	Status    string `gorm:"type:varchar(20);default:'PENDING'"`

	ApprovedBy *uint
	Approver   User `gorm:"foreignKey:ApprovedBy"`

	CreatedAt time.Time
}
