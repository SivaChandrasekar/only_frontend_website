package controllers

import (
	"architect-backend/config"
	"architect-backend/models"

	"github.com/gin-gonic/gin"
)

func CreateFeedback(c *gin.Context) {

	var fb models.Feedback

	if err := c.ShouldBindJSON(&fb); err != nil {
		c.JSON(400, gin.H{"error": err.Error()})
		return
	}

	_, err := config.DB.Exec(
		"INSERT INTO feedbacks (client_name, description, company) VALUES (?, ?, ?)",
		fb.ClientName, fb.Description, fb.Company,
	)

	if err != nil {
		c.JSON(500, gin.H{"error": err.Error()})
		return
	}

	c.JSON(200, gin.H{"message": "Feedback added"})
}

func GetFeedbacks(c *gin.Context) {

	rows, err := config.DB.Query("SELECT * FROM feedbacks ORDER BY id DESC")
	if err != nil {
		c.JSON(500, gin.H{"error": err.Error()})
		return
	}
	defer rows.Close()

	var feedbacks []models.Feedback

	for rows.Next() {
		var fb models.Feedback
		rows.Scan(&fb.ID, &fb.ClientName, &fb.Description, &fb.Company, new(string))
		feedbacks = append(feedbacks, fb)
	}

	c.JSON(200, feedbacks)
}

func UpdateFeedback(c *gin.Context) {

	id := c.Param("id")

	var fb models.Feedback
	c.ShouldBindJSON(&fb)

	_, err := config.DB.Exec(
		"UPDATE feedbacks SET client_name=?, description=?, company=? WHERE id=?",
		fb.ClientName, fb.Description, fb.Company, id,
	)

	if err != nil {
		c.JSON(500, gin.H{"error": err.Error()})
		return
	}

	c.JSON(200, gin.H{"message": "Feedback updated"})
}

func DeleteFeedback(c *gin.Context) {

	id := c.Param("id")

	_, err := config.DB.Exec("DELETE FROM feedbacks WHERE id=?", id)
	if err != nil {
		c.JSON(500, gin.H{"error": err.Error()})
		return
	}

	c.JSON(200, gin.H{"message": "Feedback deleted"})
}
