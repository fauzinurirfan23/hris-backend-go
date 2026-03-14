package handlers

import (
	"net/http"

	"hris-backend-go/config"
	"hris-backend-go/models"

	"github.com/gin-gonic/gin"
)

func GetProfile(c *gin.Context) {

	userIDInterface, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{
			"error": "Unauthorized",
		})
		return
	}

	userID := uint(userIDInterface.(float64))

	var user models.User

	if err := config.DB.
		Select("id, email, role").
		First(&user, userID).Error; err != nil {

		c.JSON(http.StatusNotFound, gin.H{
			"error": "User not found",
		})
		return
	}

	c.JSON(http.StatusOK, user)
}

func GetAllEmployees(c *gin.Context) {

	var users []models.User

	config.DB.
		Where("role = ?", "employee").
		Find(&users)

	c.JSON(200, gin.H{
		"data": users,
	})

}
