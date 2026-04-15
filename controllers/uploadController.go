package controllers

import (
	"fmt"
	"net/http"
	"path/filepath"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
)

func UploadFile(c *gin.Context) {

	file, err := c.FormFile("file")
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "File not found"})
		return
	}

	// ✅ GET EXTENSION
	ext := strings.ToLower(filepath.Ext(file.Filename))

	// ✅ ALLOWED TYPES
	allowed := map[string]bool{
		".jpg":  true,
		".jpeg": true,
		".png":  true,
		".webp": true,
		".mp4":  true,
	}

	if !allowed[ext] {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Only jpg, jpeg, png, webp, mp4 allowed",
		})
		return
	}

	// ✅ UNIQUE FILE NAME (IMPORTANT)
	fileName := fmt.Sprintf("%d%s", time.Now().Unix(), ext)
	path := "uploads/" + fileName

	fmt.Println("Saving file to:", path)

	if err := c.SaveUploadedFile(file, path); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Save failed"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "File uploaded",
		"url":     "/uploads/" + fileName,
	})
}
