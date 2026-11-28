package controllers

import (
	"architect-backend/config"
	"architect-backend/models"

	"github.com/gin-gonic/gin"
)

func SaveCompanyRegister(c *gin.Context) {
	var cr models.CompanyRegister

	if err := c.ShouldBindJSON(&cr); err != nil {
		c.JSON(400, gin.H{"error": err.Error()})
		return
	}

	var count int
	config.DB.QueryRow("SELECT COUNT(*) FROM company_register").Scan(&count)

	if count == 0 {
		_, err := config.DB.Exec("INSERT INTO company_register (title) VALUES (?)", cr.Title)
		if err != nil {
			c.JSON(500, gin.H{"error": err.Error()})
			return
		}
	} else {
		_, err := config.DB.Exec("UPDATE company_register SET title=? ORDER BY id DESC LIMIT 1", cr.Title)
		if err != nil {
			c.JSON(500, gin.H{"error": err.Error()})
			return
		}
	}

	c.JSON(200, gin.H{"message": "Company register saved"})
}

func GetCompanyRegister(c *gin.Context) {
	var cr models.CompanyRegister

	err := config.DB.QueryRow("SELECT id, title, created_at FROM company_register ORDER BY id DESC LIMIT 1").Scan(&cr.ID, &cr.Title, &cr.CreatedAt)
	if err != nil {
		c.JSON(200, models.CompanyRegister{Title: "© 2024 THE CURATED CANVAS. ALL RIGHTS RESERVED."})
		return
	}

	c.JSON(200, cr)
}
