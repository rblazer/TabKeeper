package main

import (
	"log"
	"net/http"
	"tabkeeper/models"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/joho/godotenv"
)

var tabs []models.Tab

func init() {
	if err := godotenv.Load(); err != nil {
		log.Fatalf("Error loading .env file: %v", err)
	}
}

func main() {
	router := gin.Default()
	router.POST("/api/tabs", createTab)
	router.GET("/api/tabs", getTabs)
	router.Run()
}

func createTab(c *gin.Context) {
	var newTab models.Tab
	if err := c.ShouldBindJSON(&newTab); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if newTab.Type.Validate() != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Only guitar or bass is a valid type for a tablature"})
		return
	}

	newTab.ID = uuid.New().String()
	tabs = append(tabs, newTab)
	c.JSON(http.StatusCreated, newTab)
}

func getTabs(c *gin.Context) {
	c.JSON(http.StatusAccepted, tabs)
}
