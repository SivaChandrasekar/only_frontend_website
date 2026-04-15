package controllers

import (
	"architect-backend/config"
	"architect-backend/models"

	"github.com/gin-gonic/gin"
)

func SaveLocation(c *gin.Context) {

	var loc models.Location

	if err := c.ShouldBindJSON(&loc); err != nil {
		c.JSON(400, gin.H{"error": err.Error()})
		return
	}

	// check if exists (only one location)
	var count int
	config.DB.QueryRow("SELECT COUNT(*) FROM locations").Scan(&count)

	if count == 0 {
		// insert
		_, err := config.DB.Exec(
			`INSERT INTO locations 
			(name, address, city, postal_code, country, lat, lng, zoom, marker_title, marker_color) 
			VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
			loc.Name, loc.Address, loc.City, loc.PostalCode, loc.Country,
			loc.Lat, loc.Lng, loc.Zoom, loc.MarkerTitle, loc.MarkerColor,
		)

		if err != nil {
			c.JSON(500, gin.H{"error": err.Error()})
			return
		}
	} else {
		// update
		_, err := config.DB.Exec(
			`UPDATE locations SET 
			name=?, address=?, city=?, postal_code=?, country=?, lat=?, lng=?, zoom=?, marker_title=?, marker_color=?`,
			loc.Name, loc.Address, loc.City, loc.PostalCode, loc.Country,
			loc.Lat, loc.Lng, loc.Zoom, loc.MarkerTitle, loc.MarkerColor,
		)

		if err != nil {
			c.JSON(500, gin.H{"error": err.Error()})
			return
		}
	}

	c.JSON(200, gin.H{"message": "Location saved"})
}

func GetLocation(c *gin.Context) {

	var loc models.Location

	err := config.DB.QueryRow(
		`SELECT id, name, address, city, postal_code, country, lat, lng, zoom, marker_title, marker_color 
		 FROM locations LIMIT 1`,
	).Scan(
		&loc.ID, &loc.Name, &loc.Address, &loc.City, &loc.PostalCode,
		&loc.Country, &loc.Lat, &loc.Lng, &loc.Zoom, &loc.MarkerTitle, &loc.MarkerColor,
	)

	if err != nil {
		c.JSON(404, gin.H{"error": "No location found"})
		return
	}

	c.JSON(200, loc)
}

func DeleteLocation(c *gin.Context) {

	// delete all (since only one location)
	_, err := config.DB.Exec("DELETE FROM locations")

	if err != nil {
		c.JSON(500, gin.H{"error": err.Error()})
		return
	}

	c.JSON(200, gin.H{"message": "Location deleted"})
}
