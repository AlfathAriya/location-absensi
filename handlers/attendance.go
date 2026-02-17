package handlers

import (
	"context"
	"location-absensi/config"
	"location-absensi/models"
	"location-absensi/utils"
	"net/http"
	"os"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

func CheckIn(c *gin.Context) {
	userID, _ := c.Get("user_id")
	var input struct {
		Latitude  float64 `json:"latitude"`
		Longitude float64 `json:"longitude"`
		CheckType string  `json:"check_type"` // "IN" or "OUT"
	}

	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	officeLat, _ := strconv.ParseFloat(os.Getenv("OFFICE_LAT"), 64)
	officeLong, _ := strconv.ParseFloat(os.Getenv("OFFICE_LONG"), 64)
	maxRadius, _ := strconv.ParseFloat(os.Getenv("OFFICE_RADIUS_METERS"), 64)

	distance := utils.CalculateDistance(input.Latitude, input.Longitude, officeLat, officeLong)

	if distance > maxRadius {
		c.JSON(http.StatusForbidden, gin.H{
			"error":    "You are outside the office radius",
			"distance": distance,
			"allowed":  maxRadius,
		})
		return
	}

	objID, _ := primitive.ObjectIDFromHex(userID.(string))
	attendance := models.Attendance{
		UserID:    objID,
		CheckType: input.CheckType,
		Latitude:  input.Latitude,
		Longitude: input.Longitude,
		Timestamp: time.Now(),
	}

	collection := config.DB.Collection("attendance")
	_, err := collection.InsertOne(context.TODO(), attendance)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to record attendance"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Attendance recorded successfully", "type": input.CheckType})
}

func GetUserHistory(c *gin.Context) {
	userID, _ := c.Get("user_id")
	objID, _ := primitive.ObjectIDFromHex(userID.(string))

	collection := config.DB.Collection("attendance")
	cursor, err := collection.Find(context.TODO(), bson.M{"user_id": objID})
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch history"})
		return
	}
	defer cursor.Close(context.TODO())

	var history []models.Attendance
	if err = cursor.All(context.TODO(), &history); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to decode history"})
		return
	}

	c.JSON(http.StatusOK, history)
}
