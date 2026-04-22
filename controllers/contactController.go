package controllers

import (
	"architect-backend/config"
	"architect-backend/models"
	"architect-backend/utils"
	"log"

	"github.com/gin-gonic/gin"
)

func CreateContact(c *gin.Context) {
	var lead models.ContactLead

	if err := c.ShouldBindJSON(&lead); err != nil {
		c.JSON(400, gin.H{"error": "Invalid form data"})
		return
	}

	// 1. Save to Database
	_, err := config.DB.Exec(
		"INSERT INTO contact_leads (first_name, last_name, email, phone, comments) VALUES (?, ?, ?, ?, ?)",
		lead.FirstName, lead.LastName, lead.Email, lead.Phone, lead.Comments,
	)

	if err != nil {
		c.JSON(500, gin.H{"error": "Failed to save inquiry: " + err.Error()})
		return
	}

	// 2. Send Email (Asynchronous)
	go func(l models.ContactLead) {
		err := utils.SendInquiryEmail(l)
		if err != nil {
			log.Printf("❌ Failed to send inquiry email: %v", err)
		} else {
			log.Printf("✅ Inquiry email sent for: %s %s", l.FirstName, l.LastName)
		}
	}(lead)

	c.JSON(200, gin.H{"message": "Thank you! We have received your inquiry."})
}

func GetContactLeads(c *gin.Context) {
	rows, err := config.DB.Query("SELECT id, first_name, last_name, email, phone, comments FROM contact_leads ORDER BY id DESC")
	if err != nil {
		c.JSON(500, gin.H{"error": err.Error()})
		return
	}
	defer rows.Close()

	var leads []models.ContactLead
	for rows.Next() {
		var l models.ContactLead
		rows.Scan(&l.ID, &l.FirstName, &l.LastName, &l.Email, &l.Phone, &l.Comments)
		leads = append(leads, l)
	}

	c.JSON(200, leads)
}
