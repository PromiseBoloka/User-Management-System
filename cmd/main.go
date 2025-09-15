package main

import (
	"log"
	"myproject/config"
	"myproject/models"
	"time"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

var db *gorm.DB

func main() {
	// Connect to DB
	database, err := config.ConnectDB()
	if err != nil {
		log.Fatal("Failed to connect database:", err)
	}
	db = database
	log.Println("Database connected successfully")

	// Auto-migrate
	db.AutoMigrate(&models.User{})

	// Setup router
	r := gin.Default()
	r.Use(cors.Default())

	// Routes
	r.GET("/users", getUsers)
	r.POST("/users", createUser)
	r.PUT("/users/:id", updateUser)
	r.DELETE("/users/:id", deleteUser)

	log.Println("Server running on http://localhost:8080")
	r.Run(":8080")
}

// Handlers
func getUsers(c *gin.Context) {
	var users []models.User
	db.Find(&users)
	c.JSON(200, users)
}

func createUser(c *gin.Context) {
	var input struct {
		Email     string `json:"email"`
		Username  string `json:"username"`
		FirstName string `json:"firstName"`
		LastName  string `json:"lastName"`
		Password  string `json:"password"`
	}

	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(400, gin.H{"error": err.Error()})
		return
	}

	// Hash password
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(input.Password), bcrypt.DefaultCost)
	if err != nil {
		c.JSON(500, gin.H{"error": "Failed to hash password"})
		return
	}

	user := models.User{
		Email:        input.Email,
		Username:     input.Username,
		FirstName:    input.FirstName,
		LastName:     input.LastName,
		PasswordHash: string(hashedPassword),
		IsActive:     true,
		IsVerified:   false,
	}

	db.Create(&user)
	c.JSON(201, user)
}

func updateUser(c *gin.Context) {
	id := c.Param("id")
	var user models.User
	if err := db.First(&user, id).Error; err != nil {
		c.JSON(404, gin.H{"error": "User not found"})
		return
	}

	var input struct {
		Email     string `json:"email"`
		Username  string `json:"username"`
		FirstName string `json:"firstName"`
		LastName  string `json:"lastName"`
		Password  string `json:"password"`
	}

	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(400, gin.H{"error": err.Error()})
		return
	}

	user.Email = input.Email
	user.Username = input.Username
	user.FirstName = input.FirstName
	user.LastName = input.LastName

	if input.Password != "" {
		hashedPassword, err := bcrypt.GenerateFromPassword([]byte(input.Password), bcrypt.DefaultCost)
		if err != nil {
			c.JSON(500, gin.H{"error": "Failed to hash password"})
			return
		}
		user.PasswordHash = string(hashedPassword)
	}

	user.LastLogin = &time.Time{}
	db.Save(&user)
	c.JSON(200, user)
}

func deleteUser(c *gin.Context) {
	id := c.Param("id")
	var user models.User
	if err := db.First(&user, id).Error; err != nil {
		c.JSON(404, gin.H{"error": "User not found"})
		return
	}
	db.Delete(&user)
	c.JSON(200, gin.H{"message": "User deleted"})
}
