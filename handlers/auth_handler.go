package handlers

import (
	"database/sql"
	// "net/http"
	"os"
	"time"

	"task-manager/database"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"
)

func Login(c *gin.Context) {
	var body struct {
		Email    string `json:"email"`
		Password string `json:"password"`
	}

	if err := c.ShouldBindJSON(&body); err != nil {
		c.JSON(400, gin.H{"error": "invalid request"})
		return
	}

	var id int
	var hashed string

	err := database.DB.QueryRow(
		"SELECT id, password FROM users WHERE email=?",
		body.Email,
	).Scan(&id, &hashed)

	if err == sql.ErrNoRows {
		c.JSON(401, gin.H{"error": "email not found"})
		return
	}

	if bcrypt.CompareHashAndPassword([]byte(hashed), []byte(body.Password)) != nil {
		c.JSON(401, gin.H{"error": "wrong password"})
		return
	}

	claims := jwt.MapClaims{
		"user_id": id,
		"exp":     time.Now().Add(24 * time.Hour).Unix(),
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	signed, _ := token.SignedString([]byte(os.Getenv("JWT_SECRET")))

	c.JSON(200, gin.H{
		"token": signed,
	})
}
