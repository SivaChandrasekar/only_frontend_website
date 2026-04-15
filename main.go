package main

import (
	"architect-backend/config"
	"architect-backend/routes"

	"github.com/gin-gonic/gin"
)

func main() {

	r := gin.Default()

	config.ConnectDB()

	r.Static("/uploads", "./uploads")

	routes.SetupRoutes(r)

	r.Run(":8090")
}
