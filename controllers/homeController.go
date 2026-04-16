package controllers

import (
	"architect-backend/config"
	"architect-backend/models"
	"bytes"
	"database/sql"
	"encoding/json"
	"io"
	"net/http"

	"github.com/gin-gonic/gin"
)

// CREATE
func CreateHome(c *gin.Context) {
	body, err := io.ReadAll(c.Request.Body)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Failed to read request body"})
		return
	}

	trimmed := bytes.TrimSpace(body)
	if len(trimmed) == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Empty body"})
		return
	}

	if trimmed[0] == '[' {
		var data []models.HomeSection
		if err := json.Unmarshal(body, &data); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		for _, item := range data {
			query := "INSERT INTO home_sections (section_type, title, description, image_url, company_name) VALUES (?, ?, ?, ?, ?)"
			_, err := config.DB.Exec(query, item.SectionType, item.Title, item.Description, item.ImageURL, item.CompanyName)
			if err != nil {
				c.JSON(http.StatusInternalServerError, gin.H{"error": "Insert failed for an item: " + err.Error()})
				return
			}
		}
	} else {
		var item models.HomeSection
		if err := json.Unmarshal(body, &item); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		query := "INSERT INTO home_sections (section_type, title, description, image_url, company_name) VALUES (?, ?, ?, ?, ?)"
		_, err := config.DB.Exec(query, item.SectionType, item.Title, item.Description, item.ImageURL, item.CompanyName)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Insert failed: " + err.Error()})
			return
		}
	}

	c.JSON(http.StatusOK, gin.H{"message": "Created successfully"})
}

func GetHome(c *gin.Context) {
	rows, err := config.DB.Query("SELECT id, section_type, title, description, image_url, company_name FROM home_sections")
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Fetch failed: " + err.Error()})
		return
	}
	defer rows.Close()

	var sections []models.HomeSection

	for rows.Next() {
		var s models.HomeSection
		var sectionType, title, desc, imgURL, company sql.NullString

		if err := rows.Scan(&s.ID, &sectionType, &title, &desc, &imgURL, &company); err != nil {
			// Instead of failing the entire request, just skip or let it be empty, 
			// but at least print to log. We will return error to user so they know.
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Scan failed: " + err.Error()})
			return
		}

		s.SectionType = sectionType.String
		s.Title = title.String
		s.Description = desc.String
		s.ImageURL = imgURL.String
		s.CompanyName = company.String

		sections = append(sections, s)
	}

	c.JSON(http.StatusOK, sections)
}

func UpdateHome(c *gin.Context) {
	id := c.Param("id")

	var data models.HomeSection
	c.ShouldBindJSON(&data)

	query := "UPDATE home_sections SET section_type=?, title=?, description=?, image_url=?, company_name=? WHERE id=?"

	_, err := config.DB.Exec(query,
		data.SectionType,
		data.Title,
		data.Description,
		data.ImageURL,
		data.CompanyName,
		id,
	)

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Update failed: " + err.Error()})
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
