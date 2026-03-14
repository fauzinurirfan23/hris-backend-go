package handlers

import (
	"fmt"
	"net/http"
	"time"

	"hris-backend-go/config"
	"hris-backend-go/models"

	"github.com/gin-gonic/gin"
)

type LeaveRequestInput struct {
	StartDate string `json:"start_date"`
	EndDate   string `json:"end_date"`
	Reason    string `json:"reason"`
}

type UpdateLeaveStatusInput struct {
	Status string `json:"status"`
}

func parseDate(dateStr string) (time.Time, error) {
	return time.Parse("2006-01-02", dateStr)
}

func CreateLeave(c *gin.Context) {

	userIDInterface, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{
			"error": "Unauthorized",
		})
		return
	}

	userID := uint(userIDInterface.(float64))
	fmt.Println("UserID:", userID)

	var input LeaveRequestInput

	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Invalid input",
		})
		return
	}

	startDate, err := parseDate(input.StartDate)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Invalid start_date format (use YYYY-MM-DD)",
		})
		return
	}

	endDate, err := parseDate(input.EndDate)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Invalid end_date format (use YYYY-MM-DD)",
		})
		return
	}

	leave := models.Leave{
		EmployeeID: userID,
		StartDate:  startDate,
		EndDate:    endDate,
		Reason:     input.Reason,
		Status:     "PENDING",
	}

	result := config.DB.Create(&leave)

	if result.Error != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": result.Error.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Leave request submitted",
		"data":    leave,
	})
}

func GetAllLeaves(c *gin.Context) {

	var leaves []models.Leave

	err := config.DB.
		Preload("Employee").
		Preload("Approver").
		Order("created_at desc").
		Find(&leaves).Error

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Failed to fetch leave requests",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"data": leaves,
	})
}

func UpdateLeaveStatus(c *gin.Context) {

	leaveID := c.Param("id")

	adminIDInterface, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{
			"error": "Unauthorized",
		})
		return
	}

	adminID := uint(adminIDInterface.(float64))

	var input UpdateLeaveStatusInput

	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Invalid input",
		})
		return
	}

	if input.Status != "APPROVED" && input.Status != "REJECTED" {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Status must be APPROVED or REJECTED",
		})
		return
	}

	var leave models.Leave

	if err := config.DB.First(&leave, leaveID).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{
			"error": "Leave request not found",
		})
		return
	}

	leave.Status = input.Status
	leave.ApprovedBy = &adminID

	config.DB.Save(&leave)

	c.JSON(http.StatusOK, gin.H{
		"message": "Leave status updated",
		"data":    leave,
	})
}

func GetMyLeaves(c *gin.Context) {

	userIDInterface, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{
			"error": "Unauthorized",
		})
		return
	}

	userID := uint(userIDInterface.(float64))

	var leaves []models.Leave

	err := config.DB.
		Where("employee_id = ?", userID).
		Preload("Employee").
		Preload("Approver").
		Order("created_at desc").
		Find(&leaves).Error

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Failed to fetch leaves",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"data": leaves,
	})
}
