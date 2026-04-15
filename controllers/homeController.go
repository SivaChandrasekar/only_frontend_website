package controllers

import (
	"architect-backend/config"
	"architect-backend/models"
	"net/http"

	"github.com/gin-gonic/gin"
)

// CREATE
func CreateHome(c *gin.Context) {
	var data models.HomeSection

	if err := c.ShouldBindJSON(&data); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	query := "INSERT INTO home_sections (section_type, title, description, image_url, company_name) VALUES (?, ?, ?, ?, ?)"

	_, err := config.DB.Exec(query,
		data.SectionType,
		data.Title,
		data.Description,
		data.ImageURL,
		data.CompanyName,
	)

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Insert failed"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Created successfully"})
}

func GetHome(c *gin.Context) {
	rows, err := config.DB.Query("SELECT * FROM home_sections")
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Fetch failed"})
		return
	}

	var sections []models.HomeSection

	for rows.Next() {
		var s models.HomeSection
		rows.Scan(&s.ID, &s.SectionType, &s.Title, &s.Description, &s.ImageURL, &s.CompanyName)
		sections = append(sections, s)
	}

	c.JSON(http.StatusOK, sections)
}

func UpdateHome(c *gin.Context) {
	id := c.Param("id")

	var data models.HomeSection
	c.ShouldBindJSON(&data)

	query := "UPDATE home_sections SET title=?, description=?, image_url=? WHERE id=?"

	_, err := config.DB.Exec(query,
		data.Title,
		data.Description,
		data.ImageURL,
		id,
	)

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Update failed"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Updated"})
}

func DeleteHome(c *gin.Context) {
	id := c.Param("id")

	_, err := config.DB.Exec("DELETE FROM home_sections WHERE id=?", id)

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Delete failed"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Deleted"})
}
