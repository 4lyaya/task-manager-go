package handlers

import "github.com/gin-gonic/gin"

func GetTasks(c *gin.Context) {
	c.JSON(200, gin.H{"tasks": []string{}})
}

func CreateTask(c *gin.Context) {
	c.JSON(201, gin.H{"message": "task created"})
}
