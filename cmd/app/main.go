package main

import (
	"os"

	"task-manager/internal/config"
	"task-manager/internal/routes"
	"task-manager/internal/seeders"

	"github.com/gin-gonic/gin"
)

func main() {
	config.LoadEnv()
	config.ConnectDB()
	config.Migrate()

	seeders.SeedAdmin()

	r := gin.Default()
	routes.Setup(r)

	r.Run(":" + os.Getenv("APP_PORT"))
}
