package handlers

import (
	"hris-backend-go/config"
	"hris-backend-go/models"
	"net/http"

	"golang.org/x/crypto/bcrypt"

	"github.com/gin-gonic/gin"
)

func CreateJobPosition(c *gin.Context) {
	var job models.JobPosition

	if err := c.ShouldBindJSON(&job); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	config.DB.Create(&job)

	c.JSON(http.StatusOK, gin.H{
		"message": "Job opening created",
		"data":    job,
	})
}

func GetAllJobPositions(c *gin.Context) {
	var jobs []models.JobPosition
	config.DB.Find(&jobs)

	c.JSON(http.StatusOK, gin.H{"data": jobs})
}

func ApplyJob(c *gin.Context) {
	var candidate models.Candidate

	if err := c.ShouldBindJSON(&candidate); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	config.DB.Create(&candidate)

	c.JSON(http.StatusOK, gin.H{
		"message": "Application submitted",
		"data":    candidate,
	})
}

func GetAllCandidates(c *gin.Context) {
	var candidates []models.Candidate
	config.DB.Find(&candidates)

	c.JSON(http.StatusOK, gin.H{"data": candidates})
}

func UpdateCandidateStatus(c *gin.Context) {
	id := c.Param("id")

	var candidate models.Candidate
	if err := config.DB.First(&candidate, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Candidate not found"})
		return
	}

	var input struct {
		Status string `json:"status"`
	}

	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// 🔥 JIKA ACCEPTED → CREATE USER DULU
	if input.Status == "accepted" {

		// Cek existing user
		var existingUser models.User
		if err := config.DB.Where("email = ?", candidate.Email).First(&existingUser).Error; err == nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "User already exists"})
			return
		}

		hashedPassword, err := bcrypt.GenerateFromPassword(
			[]byte("123456"),
			bcrypt.DefaultCost,
		)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to hash password"})
			return
		}

		user := models.User{
			Email:    candidate.Email,
			Password: string(hashedPassword),
			Role:     "employee",
		}

		if err := config.DB.Create(&user).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create user"})
			return
		}
	}

	// 🔥 Baru update status kalau semua aman
	candidate.Status = input.Status
	config.DB.Save(&candidate)

	c.JSON(http.StatusOK, gin.H{
		"message": "Candidate updated",
		"data":    candidate,
	})
}
