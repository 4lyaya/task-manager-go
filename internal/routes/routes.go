package routes

import (
	"task-manager/internal/handlers"
	"task-manager/internal/middleware"

	"github.com/gin-gonic/gin"
)

func Setup(r *gin.Engine) {
	r.POST("/register", handlers.Register)
	r.POST("/login", handlers.Login)

	auth := r.Group("/tasks")
	auth.Use(middleware.JWTAuth())
	{
		auth.GET("", handlers.GetTasks)
		auth.POST("", handlers.CreateTask)
	}
}
