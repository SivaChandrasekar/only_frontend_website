package controllers

import (
	"fmt"
	"image"
	"image/jpeg"
	"image/png"
	"log"
	"net/http"
	"os"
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

	// ✅ ULTRA-UNIQUE FILE NAME (Nano + Random to prevent batch collisions)
	randNum := time.Now().UnixNano() % 10000
	fileName := fmt.Sprintf("%d_%d%s", time.Now().UnixNano(), randNum, ext)
	path := "uploads/" + fileName

	fmt.Println("Saving file to:", path)

	// 1. SAVE RAW FILE FIRST
	if err := c.SaveUploadedFile(file, path); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Save failed"})
		return
	}

	// 2. OPTIMIZE IF IMAGE
	// if ext == ".jpg" || ext == ".jpeg" || ext == ".png" {
	// 	go optimizeImage(path, ext) // run in background for faster response
	// }

	c.JSON(http.StatusOK, gin.H{
		"message": "File uploaded",
		"url":     "/uploads/" + fileName,
	})
}

// 🖼️ HELPER TO COMPRESS IMAGES
func optimizeImage(path string, ext string) {
	file, err := os.Open(path)
	if err != nil {
		log.Println("Optimize open fail:", err)
		return
	}

	var img image.Image
	if ext == ".jpg" || ext == ".jpeg" {
		img, err = jpeg.Decode(file)
	} else if ext == ".png" {
		img, err = png.Decode(file)
	}

	file.Close() // close read access

	if err != nil {
		log.Println("Optimize decode fail:", err)
		return
	}

	// RE-OPEN FOR WRITING
	outFile, err := os.Create(path)
	if err != nil {
		log.Println("Optimize create fail:", err)
		return
	}
	defer outFile.Close()

	if ext == ".jpg" || ext == ".jpeg" {
		// 80% Quality is professional standard
		jpeg.Encode(outFile, img, &jpeg.Options{Quality: 80})
	} else if ext == ".png" {
		// Best compression for PNG
		png.Encode(outFile, img)
	}

	log.Println("✅ Image Optimized:", path)
}
