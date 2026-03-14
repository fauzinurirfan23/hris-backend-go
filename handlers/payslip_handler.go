package handlers

import (
	"net/http"

	"hris-backend-go/config"
	"hris-backend-go/models"

	"github.com/gin-gonic/gin"
)

type CreatePayslipInput struct {
	EmployeeID uint    `json:"employee_id" binding:"required"`
	BaseSalary float64 `json:"base_salary" binding:"required"`
	Bonus      float64 `json:"bonus"`
	Deduction  float64 `json:"deduction"`
	Month      int     `json:"month" binding:"required"`
	Year       int     `json:"year" binding:"required"`
}

func CreatePayslip(c *gin.Context) {
	var input CreatePayslipInput

	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid input"})
		return
	}

	// 1️⃣ Cek apakah employee ada
	var user models.User
	if err := config.DB.First(&user, input.EmployeeID).Error; err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Employee not found"})
		return
	}

	// 2️⃣ Cek duplicate payslip
	var existing models.Payslip
	err := config.DB.
		Where("employee_id = ? AND month = ? AND year = ?",
			input.EmployeeID, input.Month, input.Year).
		First(&existing).Error

	if err == nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Payslip already exists for this employee in this month",
		})
		return
	}

	// 3️⃣ Hitung total
	total := input.BaseSalary + input.Bonus - input.Deduction

	payslip := models.Payslip{
		EmployeeID:  input.EmployeeID,
		BaseSalary:  input.BaseSalary,
		Bonus:       input.Bonus,
		Deduction:   input.Deduction,
		TotalSalary: total,
		Month:       input.Month,
		Year:        input.Year,
	}

	if err := config.DB.Create(&payslip).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Failed to create payslip",
		})
		return
	}

	// 🔥 Reload dengan preload
	config.DB.Preload("Employee").First(&payslip, payslip.ID)

	c.JSON(http.StatusOK, gin.H{
		"message": "Payslip created successfully",
		"data":    payslip,
	})
}

func GetAllPayslips(c *gin.Context) {
	var payslips []models.Payslip

	// Optional query filter
	month := c.Query("month")
	year := c.Query("year")

	db := config.DB.Preload("Employee")

	if month != "" && year != "" {
		db = db.Where("month = ? AND year = ?", month, year)
	}

	if err := db.Order("created_at desc").Find(&payslips).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Failed to fetch payslips",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"data": payslips,
	})
}

func GetMyPayslips(c *gin.Context) {
	userIDInterface, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{
			"error": "Unauthorized",
		})
		return
	}

	// Karena claims dari map biasanya float64
	userIDFloat, ok := userIDInterface.(float64)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{
			"error": "Invalid user ID format",
		})
		return
	}

	userID := uint(userIDFloat)

	var payslips []models.Payslip

	if err := config.DB.
		Preload("Employee").
		Where("employee_id = ?", userID).
		Order("year desc, month desc").
		Find(&payslips).Error; err != nil {

		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Failed to fetch payslips",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"data": payslips,
	})
}
