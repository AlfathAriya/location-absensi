package handlers

import (
	"context"
	"fmt"
	"location-absensi/config"
	"location-absensi/models"
	"location-absensi/utils"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
)

func Register(c *gin.Context) {
	var input struct {
		Name     string `json:"name"`
		Email    string `json:"email"`
		Password string `json:"password"`
	}

	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Check if email already exists
	collection := config.DB.Collection("users")
	var existingUser models.User
	err := collection.FindOne(context.TODO(), bson.M{"email": input.Email}).Decode(&existingUser)
	if err == nil {
		c.JSON(http.StatusConflict, gin.H{"error": "Email already exists"})
		return
	}

	hashedPassword, err := utils.HashPassword(input.Password)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Could not hash password"})
		return
	}

	user := models.User{
		Name:      input.Name,
		Email:     input.Email,
		Password:  hashedPassword,
		Role:      "employee",
		Status:    "pending",
		CreatedAt: time.Now(),
	}

	_, err = collection.InsertOne(context.TODO(), user)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Could not create user"})
		return
	}

	c.JSON(http.StatusCreated, gin.H{"message": "User registered successfully. Please wait for admin approval."})
}

func Login(c *gin.Context) {
	var input struct {
		Email    string `json:"email"`
		Password string `json:"password"`
	}
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	collection := config.DB.Collection("users")
	var user models.User
	err := collection.FindOne(context.TODO(), bson.M{"email": input.Email}).Decode(&user)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid email or password"})
		return
	}

	if !utils.CheckPasswordHash(input.Password, user.Password) {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid email or password"})
		return
	}

	if user.Status != "approved" {
		c.JSON(http.StatusForbidden, gin.H{"error": "Account not approved yet"})
		return
	}

	token, err := utils.GenerateToken(user.ID.Hex(), user.Role)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Could not generate token"})
		return
	}

	// Set cookie (REMOVED)
	// c.SetCookie("token", token, 3600*24, "/", "", false, true)
	c.JSON(http.StatusOK, gin.H{"message": "Login successful", "token": token, "role": user.Role})
}

func CreateDefaultAdmin() {
	collection := config.DB.Collection("users")
	var admin models.User
	err := collection.FindOne(context.TODO(), bson.M{"email": "admin@company.com"}).Decode(&admin)
	if err == mongo.ErrNoDocuments {
		hashedPassword, _ := utils.HashPassword("admin123")
		admin = models.User{
			Name:      "Admin",
			Email:     "admin@company.com",
			Password:  hashedPassword,
			Role:      "admin",
			Status:    "approved",
			CreatedAt: time.Now(),
		}
		_, err := collection.InsertOne(context.TODO(), admin)
		if err != nil {
			fmt.Println("Failed to create default admin:", err)
		} else {
			fmt.Println("Default admin created: admin@company.com / admin123")
		}
	}
}
