package controllers

import (
	"architect-backend/config"
	"architect-backend/models"

	"github.com/gin-gonic/gin"
)

func GetAbout(c *gin.Context) {
	// Auto-migrate: Add new columns if they don't exist
	cols := []string{"craft_title", "craft_heading", "craft_f1_title", "craft_f1_desc", "craft_f2_title", "craft_f2_desc"}
	for _, col := range cols {
		_, _ = config.DB.Exec("ALTER TABLE about ADD COLUMN " + col + " TEXT")
	}

	var about models.About
	err := config.DB.QueryRow(
		"SELECT id, image, title, heading, description, IFNULL(craft_title,''), IFNULL(craft_heading,''), IFNULL(craft_f1_title,''), IFNULL(craft_f1_desc,''), IFNULL(craft_f2_title,''), IFNULL(craft_f2_desc,'') FROM about LIMIT 1",
	).Scan(&about.ID, &about.Image, &about.Title, &about.Heading, &about.Description,
		&about.CraftTitle, &about.CraftHeading, &about.CraftF1Title, &about.CraftF1Desc, &about.CraftF2Title, &about.CraftF2Desc)

	if err != nil {
		c.JSON(404, gin.H{"error": "No data"})
		return
	}

	c.JSON(200, about)
}

func SaveAbout(c *gin.Context) {
	var about models.About
	c.ShouldBindJSON(&about)

	var count int
	config.DB.QueryRow("SELECT COUNT(*) FROM about").Scan(&count)

	if count == 0 {
		_, _ = config.DB.Exec(
			"INSERT INTO about (image, title, heading, description, craft_title, craft_heading, craft_f1_title, craft_f1_desc, craft_f2_title, craft_f2_desc) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)",
			about.Image, about.Title, about.Heading, about.Description,
			about.CraftTitle, about.CraftHeading, about.CraftF1Title, about.CraftF1Desc, about.CraftF2Title, about.CraftF2Desc,
		)
	} else {
		_, _ = config.DB.Exec(
			"UPDATE about SET image=?, title=?, heading=?, description=?, craft_title=?, craft_heading=?, craft_f1_title=?, craft_f1_desc=?, craft_f2_title=?, craft_f2_desc=?",
			about.Image, about.Title, about.Heading, about.Description,
			about.CraftTitle, about.CraftHeading, about.CraftF1Title, about.CraftF1Desc, about.CraftF2Title, about.CraftF2Desc,
		)
	}

	c.JSON(200, gin.H{"message": "About saved"})
}

func GetProfile(c *gin.Context) {

	var profile models.Profile

	err := config.DB.QueryRow(
		"SELECT id, image, title, description FROM about_profile LIMIT 1",
	).Scan(&profile.ID, &profile.Image, &profile.Title, &profile.Description)

	if err != nil {
		c.JSON(404, gin.H{"error": "No data"})
		return
	}

	c.JSON(200, profile)
}

func SaveProfile(c *gin.Context) {

	var profile models.Profile
	c.ShouldBindJSON(&profile)

	var count int
	config.DB.QueryRow("SELECT COUNT(*) FROM about_profile").Scan(&count)

	if count == 0 {
		_, err := config.DB.Exec(
			"INSERT INTO about_profile (image, title, description) VALUES (?, ?, ?)",
			profile.Image, profile.Title, profile.Description,
		)

		if err != nil {
			c.JSON(500, gin.H{"error": err.Error()})
			return
		}
	} else {
		_, err := config.DB.Exec(
			"UPDATE about_profile SET image=?, title=?, description=?",
			profile.Image, profile.Title, profile.Description,
		)

		if err != nil {
			c.JSON(500, gin.H{"error": err.Error()})
			return
		}
	}

	c.JSON(200, gin.H{"message": "Profile saved"})
}

func CreateExperience(c *gin.Context) {

	var exp models.Experience

	if err := c.ShouldBindJSON(&exp); err != nil {
		c.JSON(400, gin.H{"error": err.Error()})
		return
	}

	_, err := config.DB.Exec(
		"INSERT INTO experiences (year, title, description, icon) VALUES (?, ?, ?, ?)",
		exp.Year, exp.Title, exp.Description, exp.Icon,
	)

	if err != nil {
		c.JSON(500, gin.H{"error": err.Error()})
		return
	}

	c.JSON(200, gin.H{"message": "Experience added"})
}

func GetExperiences(c *gin.Context) {

	rows, err := config.DB.Query("SELECT id, year, title, description, icon FROM experiences ORDER BY year DESC")
	if err != nil {
		c.JSON(500, gin.H{"error": err.Error()})
		return
	}
	defer rows.Close()

	var list []models.Experience

	for rows.Next() {
		var exp models.Experience
		rows.Scan(&exp.ID, &exp.Year, &exp.Title, &exp.Description, &exp.Icon)
		list = append(list, exp)
	}

	c.JSON(200, list)
}

func UpdateExperience(c *gin.Context) {

	id := c.Param("id")

	var exp models.Experience
	c.ShouldBindJSON(&exp)

	_, err := config.DB.Exec(
		"UPDATE experiences SET year=?, title=?, description=?, icon=? WHERE id=?",
		exp.Year, exp.Title, exp.Description, exp.Icon, id,
	)

	if err != nil {
		c.JSON(500, gin.H{"error": err.Error()})
		return
	}

	c.JSON(200, gin.H{"message": "Updated"})
}

func DeleteExperience(c *gin.Context) {

	id := c.Param("id")

	_, err := config.DB.Exec("DELETE FROM experiences WHERE id=?", id)
	if err != nil {
		c.JSON(500, gin.H{"error": err.Error()})
		return
	}

	c.JSON(200, gin.H{"message": "Deleted"})
}
