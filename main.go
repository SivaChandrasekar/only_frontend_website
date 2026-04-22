package main

import (
	"architect-backend/config"
	"architect-backend/middleware"
	"architect-backend/routes"
	"bufio"
	"log"
	"os"
	"strings"

	"github.com/gin-gonic/gin"
)

func loadEnv() {
	file, err := os.Open(".env")
	if err != nil {
		log.Println("⚠️ No .env file found, relying on system environment variables")
		return
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		// Skip empty lines or comments
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}

		if strings.Index(line, "=") > 0 {
			parts := strings.SplitN(line, "=", 2)
			key := strings.TrimSpace(parts[0])
			value := strings.TrimSpace(parts[1])

			// Remove quotes if present
			value = strings.Trim(value, `"'`)
			
			os.Setenv(key, value)
			log.Printf("Loaded env: %s", key)
		}
	}
}

func main() {
	loadEnv()

	r := gin.Default()
	r.Use(middleware.CORSMiddleware())

	config.ConnectDB()

	r.Static("/uploads", "./uploads")

	routes.SetupRoutes(r)

	r.Run(":8090")
}
