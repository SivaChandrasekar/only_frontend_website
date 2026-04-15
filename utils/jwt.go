package utils

import (
	"time"

	"github.com/golang-jwt/jwt/v5"
)

// 🔐 secret key (keep safe)
var secretKey = []byte("my_secret_key")

// 🪪 Generate Token
func GenerateToken(username string) (string, error) {

	// payload (data inside token)
	claims := jwt.MapClaims{
		"username": username,
		"exp":      time.Now().Add(time.Hour * 1).Unix(), // ⏰ 1 hour expiry
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)

	return token.SignedString(secretKey)
}
