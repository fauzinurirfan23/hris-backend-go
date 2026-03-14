package handlers

import (
	"hris-backend-go/config"
	"hris-backend-go/models"
	"net/http"

	"github.com/gin-gonic/gin"
)

func GetAdminDashboard(c *gin.Context) {

	var totalEmployees int64
	var totalAttendance int64
	var pendingLeaves int64

	// total employee
	config.DB.Model(&models.User{}).
		Where("role = ?", "employee").
		Count(&totalEmployees)

	// attendance hari ini
	config.DB.Model(&models.Attendance{}).
		Count(&totalAttendance)

	// pending leave
	config.DB.Model(&models.Leave{}).
		Where("status = ?", "PENDING").
		Count(&pendingLeaves)

	c.JSON(http.StatusOK, gin.H{
		"employees":      totalEmployees,
		"attendance":     totalAttendance,
		"pending_leaves": pendingLeaves,
	})
}
