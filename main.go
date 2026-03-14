// package main

// import (
// 	"fmt"
// 	"log"

// 	"hris-backend-go/config"
// 	"hris-backend-go/handlers"
// 	"hris-backend-go/middleware"
// 	"hris-backend-go/models"

// 	"github.com/gin-gonic/gin"
// 	"github.com/joho/godotenv"
// )

// func main() {

// 	err := godotenv.Load()
// 	if err != nil {
// 		log.Fatal("Error loading .env file")
// 	}

// 	config.ConnectDatabase()
// 	config.DB.AutoMigrate(&models.User{}, &models.Attendance{}, &models.Leave{}, &models.Payslip{}, &models.JobPosition{},
// 		&models.Candidate{})

// 	r := gin.Default()
// 	r.POST("/register", handlers.Register)
// 	r.POST("/login", handlers.Login)
// 	r.POST("/apply", handlers.ApplyJob)

// 	// ===== PROTECTED ROUTES =====
// 	protected := r.Group("/")

// 	protected.Use(middleware.JWTAuthMiddleware())

// 	protected.POST("/check-in", handlers.CheckIn)
// 	protected.POST("/check-out", handlers.CheckOut)
// 	protected.GET("/my-attendances", handlers.GetMyAttendances)
// 	protected.GET("/attendance/today", handlers.GetTodayAttendance)
// 	protected.POST("/leaves", handlers.CreateLeave)
// 	protected.GET("/my-leaves", handlers.GetMyLeaves)
// 	protected.GET("/profile", handlers.GetProfile)
// 	protected.GET("/my-payslips", handlers.GetMyPayslips)

// 	// protected.GET("/profile", func(c *gin.Context) {

// 	// 	userID, _ := c.Get("user_id")
// 	// 	role, _ := c.Get("role")

// 	// 	c.JSON(200, gin.H{
// 	// 		"user_id": userID,
// 	// 		"role":    role,
// 	// 	})
// 	// })

// 	admin := r.Group("/admin")
// 	admin.Use(middleware.JWTAuthMiddleware())
// 	admin.Use(middleware.RoleMiddleware("admin"))

// 	admin.GET("/attendances", handlers.GetAllAttendances)
// 	admin.GET("/leaves", handlers.GetAllLeaves)
// 	admin.PATCH("/leaves/:id", handlers.UpdateLeaveStatus)
// 	admin.POST("/payslips", handlers.CreatePayslip)
// 	admin.GET("/payslips", handlers.GetAllPayslips)
// 	admin.POST("/job-positions", handlers.CreateJobPosition)
// 	admin.GET("/job-positions", handlers.GetAllJobPositions)
// 	admin.PATCH("/candidates/:id", handlers.UpdateCandidateStatus)
// 	admin.GET("/candidates", handlers.GetAllCandidates)
// 	admin.GET("/employees", handlers.GetAllEmployees)
// 	admin.GET("/dashboard", handlers.GetAdminDashboard)

// 	// admin.GET("/dashboard", func(c *gin.Context) {
// 	// 	c.JSON(200, gin.H{
// 	// 		"message": "Welcome Admin",
// 	// 	})
// 	// })

// 	r.GET("/ping", func(c *gin.Context) {
// 		c.JSON(200, gin.H{
// 			"message": "HRIS BE Running 🚀",
// 		})
// 	})

// 	fmt.Println("Server running on port 8080")
// 	r.Run(":8080")
// }

package main

import (
	"fmt"
	"log"
	"os"

	"hris-backend-go/config"
	"hris-backend-go/handlers"
	"hris-backend-go/middleware"
	"hris-backend-go/models"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
)

func main() {

	// Load .env hanya untuk local development
	err := godotenv.Load()
	if err != nil {
		fmt.Println("No .env file found, using environment variables")
	}

	// Connect Database
	config.ConnectDatabase()

	// Auto migrate tables
	config.DB.AutoMigrate(
		&models.User{},
		&models.Attendance{},
		&models.Leave{},
		&models.Payslip{},
		&models.JobPosition{},
		&models.Candidate{},
	)

	// Setup router
	r := gin.Default()

	// ===== PUBLIC ROUTES =====
	r.POST("/register", handlers.Register)
	r.POST("/login", handlers.Login)
	r.POST("/apply", handlers.ApplyJob)

	// ===== PROTECTED ROUTES =====
	protected := r.Group("/")
	protected.Use(middleware.JWTAuthMiddleware())

	protected.POST("/check-in", handlers.CheckIn)
	protected.POST("/check-out", handlers.CheckOut)
	protected.GET("/my-attendances", handlers.GetMyAttendances)
	protected.GET("/attendance/today", handlers.GetTodayAttendance)
	protected.POST("/leaves", handlers.CreateLeave)
	protected.GET("/my-leaves", handlers.GetMyLeaves)
	protected.GET("/profile", handlers.GetProfile)
	protected.GET("/my-payslips", handlers.GetMyPayslips)

	// ===== ADMIN ROUTES =====
	admin := r.Group("/admin")
	admin.Use(middleware.JWTAuthMiddleware())
	admin.Use(middleware.RoleMiddleware("admin"))

	admin.GET("/attendances", handlers.GetAllAttendances)
	admin.GET("/leaves", handlers.GetAllLeaves)
	admin.PATCH("/leaves/:id", handlers.UpdateLeaveStatus)
	admin.POST("/payslips", handlers.CreatePayslip)
	admin.GET("/payslips", handlers.GetAllPayslips)
	admin.POST("/job-positions", handlers.CreateJobPosition)
	admin.GET("/job-positions", handlers.GetAllJobPositions)
	admin.PATCH("/candidates/:id", handlers.UpdateCandidateStatus)
	admin.GET("/candidates", handlers.GetAllCandidates)
	admin.GET("/employees", handlers.GetAllEmployees)
	admin.GET("/dashboard", handlers.GetAdminDashboard)

	// ===== TEST ROUTE =====
	r.GET("/ping", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"message": "HRIS BE Running 🚀",
		})
	})

	// ===== PORT FOR RAILWAY =====
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	fmt.Println("Server running on port", port)

	err = r.Run(":" + port)
	if err != nil {
		log.Fatal("Failed to start server:", err)
	}
}
