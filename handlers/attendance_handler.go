package handlers

import (
	"fmt"
	"math"
	"net/http"
	"time"

	"hris-backend-go/config"
	"hris-backend-go/models"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func CheckIn(c *gin.Context) {

	userIDInterface, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
		return
	}

	userID := uint(userIDInterface.(float64))

	// Gunakan UTC supaya konsisten dengan DB
	now := time.Now().UTC()

	attendanceDate := time.Date(
		now.Year(),
		now.Month(),
		now.Day(),
		0, 0, 0, 0,
		time.UTC,
	)

	var existing models.Attendance

	err := config.DB.
		Where("user_id = ? AND attendance_date = ?", userID, attendanceDate).
		First(&existing).Error

	if err == nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "You have already checked in today",
		})
		return
	}

	if err != nil && err != gorm.ErrRecordNotFound {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Database error",
		})
		return
	}

	// =========================
	// CEK TERLAMBAT (IsLate)
	// =========================

	loc, _ := time.LoadLocation("Asia/Jakarta")
	localTime := now.In(loc)

	workStart := time.Date(
		localTime.Year(),
		localTime.Month(),
		localTime.Day(),
		9, 0, 0, 0,
		loc,
	)

	isLate := false
	if localTime.After(workStart) {
		isLate = true
	}

	attendance := models.Attendance{
		UserID:         userID,
		AttendanceDate: attendanceDate,
		CheckIn:        now,
		IsLate:         isLate,
		Status:         "PRESENT",
	}

	config.DB.Create(&attendance)

	c.JSON(http.StatusOK, gin.H{
		"message":  "Check-in successful",
		"check_in": now,
	})
}

func CheckOut(c *gin.Context) {

	userIDInterface, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
		return
	}

	userID := uint(userIDInterface.(float64))

	now := time.Now().UTC()

	attendanceDate := time.Date(
		now.Year(),
		now.Month(),
		now.Day(),
		0, 0, 0, 0,
		time.UTC,
	)

	var attendance models.Attendance

	err := config.DB.
		Where("user_id = ? AND attendance_date = ?", userID, attendanceDate).
		First(&attendance).Error

	if err == gorm.ErrRecordNotFound {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "You have not checked in today",
		})
		return
	}

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Database error",
		})
		return
	}

	if attendance.CheckOut != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "You have already checked out today",
		})
		return
	}

	attendance.CheckOut = &now

	// Hitung durasi kerja
	duration := now.Sub(attendance.CheckIn).Hours()
	fmt.Println("Duration:", duration)

	// Hindari nilai negatif
	if duration < 0 {
		duration = 0
	}

	// Bulatkan 2 digit
	duration = math.Round(duration*100) / 100

	attendance.WorkHours = duration

	config.DB.Save(&attendance)

	c.JSON(http.StatusOK, gin.H{
		"message":    "Check-out successful",
		"work_hours": duration,
	})
}

func GetAllAttendances(c *gin.Context) {

	date := c.Query("date")

	var attendances []models.Attendance

	query := config.DB.Preload("User")

	if date != "" {
		query = query.Where("attendance_date = ?", date)
	}

	err := query.
		Order("attendance_date desc").
		Find(&attendances).Error

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Failed to fetch attendances",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"data": attendances,
	})
}

func GetMyAttendances(c *gin.Context) {

	userIDInterface, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{
			"error": "Unauthorized",
		})
		return
	}

	userID := uint(userIDInterface.(float64))

	var attendances []models.Attendance

	err := config.DB.
		Where("user_id = ?", userID).
		Order("attendance_date desc").
		Find(&attendances).Error

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Failed to fetch attendances",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"data": attendances,
	})
}

func GetTodayAttendance(c *gin.Context) {

	userIDInterface, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{
			"error": "Unauthorized",
		})
		return
	}

	userID := uint(userIDInterface.(float64))

	now := time.Now().UTC()

	attendanceDate := time.Date(
		now.Year(),
		now.Month(),
		now.Day(),
		0, 0, 0, 0,
		time.UTC,
	)

	var attendance models.Attendance

	err := config.DB.
		Where("user_id = ? AND attendance_date = ?", userID, attendanceDate).
		First(&attendance).Error

	if err != nil {

		if err == gorm.ErrRecordNotFound {

			c.JSON(http.StatusOK, gin.H{
				"data": nil,
			})
			return
		}

		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Database error",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"data": attendance,
	})
}
