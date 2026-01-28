package seeders

import (
	"log"

	"task-manager/internal/config"
	"task-manager/internal/models"

	"golang.org/x/crypto/bcrypt"
)

func SeedAdmin() {
	var count int64

	config.DB.Model(&models.User{}).
		Where("email = ?", "admin@mail.com").
		Count(&count)

	if count > 0 {
		return
	}

	hash, _ := bcrypt.GenerateFromPassword(
		[]byte("admin123"),
		bcrypt.DefaultCost,
	)

	admin := models.User{
		Name:     "Admin",
		Email:    "admin@mail.com",
		Password: string(hash),
		Role:     "admin",
	}

	config.DB.Create(&admin)
	log.Println("Admin user seeded")
}
