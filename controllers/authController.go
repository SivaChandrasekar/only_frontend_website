package controllers

import (
	"architect-backend/config"
	"architect-backend/utils"

	"time"

	"github.com/gin-gonic/gin"

	"github.com/golang-jwt/jwt/v5"
)

type User struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

// REGISTER
func Register(c *gin.Context) {
	var user User

	if err := c.ShouldBindJSON(&user); err != nil {
		c.JSON(400, gin.H{"error": "Invalid input"})
		return
	}

	// ✅ VALIDATION
	if user.Username == "" || user.Password == "" {
		c.JSON(400, gin.H{"error": "Username and password required"})
		return
	}

	// 🔐 hash password
	hashedPassword, err := utils.HashPassword(user.Password)
	if err != nil {
		c.JSON(500, gin.H{"error": "Hash failed"})
		return
	}

	_, err = config.DB.Exec(
		"INSERT INTO users (username, password) VALUES (?, ?)",
		user.Username, hashedPassword,
	)

	if err != nil {
		c.JSON(500, gin.H{"error": "User not created"})
		return
	}

	c.JSON(200, gin.H{"message": "User registered"})
}

// 🔑 LOGIN FUNCTION
func Login(c *gin.Context) {

	var user User
	c.ShouldBindJSON(&user)

	var dbPassword string
	var role string

	err := config.DB.QueryRow(
		"SELECT password, role FROM users WHERE username=?",
		user.Username,
	).Scan(&dbPassword, &role)

	if err != nil {
		c.JSON(401, gin.H{"error": "User not found"})
		return
	}

	// check password
	if !utils.CheckPassword(user.Password, dbPassword) {
		c.JSON(401, gin.H{"error": "Invalid password"})
		return
	}

	// 🔐 CREATE TOKEN WITH EXPIRY
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"username": user.Username,
		"role":     role,
		"exp":      time.Now().Add(time.Hour * 1).Unix(), // ⏳ 1 hour expiry
	})

	tokenString, err := token.SignedString([]byte("my_secret_key"))
	if err != nil {
		c.JSON(500, gin.H{"error": "Token error"})
		return
	}

	c.JSON(200, gin.H{
		"message": "Login success",
		"token":   tokenString,
		"role":    role,
	})
}
