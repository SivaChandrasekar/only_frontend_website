package controllers

import (
	"architect-backend/config"
	"architect-backend/models"
	"database/sql"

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
			(name, address, city, postal_code, country, lat, lng, zoom, marker_title, marker_color, phone, email) 
			VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
			loc.Name, loc.Address, loc.City, loc.PostalCode, loc.Country,
			loc.Lat, loc.Lng, loc.Zoom, loc.MarkerTitle, loc.MarkerColor,
			loc.Phone, loc.Email,
		)

		if err != nil {
			c.JSON(500, gin.H{"error": err.Error()})
			return
		}
	} else {
		// update
		_, err := config.DB.Exec(
			`UPDATE locations SET 
			name=?, address=?, city=?, postal_code=?, country=?, lat=?, lng=?, zoom=?, marker_title=?, marker_color=?, phone=?, email=?`,
			loc.Name, loc.Address, loc.City, loc.PostalCode, loc.Country,
			loc.Lat, loc.Lng, loc.Zoom, loc.MarkerTitle, loc.MarkerColor,
			loc.Phone, loc.Email,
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

	// Using Null types to prevent scan errors if some fields are empty in DB
	var (
		id                                                      int
		name, addr, city, post, country, marker, col, ph, email sql.NullString
		lat, lng                                                sql.NullFloat64
		zoom                                                    sql.NullInt64
	)

	err := config.DB.QueryRow(
		`SELECT id, name, address, city, postal_code, country, lat, lng, zoom, marker_title, marker_color, phone, email 
		 FROM locations LIMIT 1`,
	).Scan(
		&id, &name, &addr, &city, &post,
		&country, &lat, &lng, &zoom, &marker, &col,
		&ph, &email,
	)

	if err != nil {
		// Instead of 404, we return an empty object with 200 status
		// to allow the frontend to show its own fallbacks gracefully.
		c.JSON(200, models.Location{
			Name:    "The Studio",
			Address: "Configure your address in the dashboard",
		})
		return
	}

	loc = models.Location{
		ID:          id,
		Name:        name.String,
		Address:     addr.String,
		City:        city.String,
		PostalCode:  post.String,
		Country:     country.String,
		Lat:         lat.Float64,
		Lng:         lng.Float64,
		Zoom:        int(zoom.Int64),
		MarkerTitle: marker.String,
		MarkerColor: col.String,
		Phone:       ph.String,
		Email:       email.String,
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
