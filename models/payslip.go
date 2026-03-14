package models

import "time"

type Payslip struct {
	ID uint `gorm:"primaryKey"`

	EmployeeID uint `gorm:"not null;uniqueIndex:idx_employee_month_year"`
	Employee   User `gorm:"foreignKey:EmployeeID"`

	BaseSalary  float64 `gorm:"type:numeric(12,2);not null"`
	Bonus       float64 `gorm:"type:numeric(12,2);default:0"`
	Deduction   float64 `gorm:"type:numeric(12,2);default:0"`
	TotalSalary float64 `gorm:"type:numeric(12,2);not null"`

	Month int `gorm:"not null;uniqueIndex:idx_employee_month_year"`
	Year  int `gorm:"not null;uniqueIndex:idx_employee_month_year"`

	CreatedAt time.Time
}
