package controllers

import (
	"architect-backend/config"
	"architect-backend/models"

	"github.com/gin-gonic/gin"
)

// 🔹 CREATE PROJECT
func CreateProject(c *gin.Context) {

	var project models.Project

	if err := c.ShouldBindJSON(&project); err != nil {
		c.JSON(400, gin.H{"error": err.Error()})
		return
	}

	result, err := config.DB.Exec(
		"INSERT INTO projects (title, description, location, cover_image, project_type) VALUES (?, ?, ?, ?, ?)",
		project.Title, project.Description, project.Location, project.CoverImage, project.ProjectType,
	)

	if err != nil {
		c.JSON(500, gin.H{"error": err.Error()})
		return
	}

	projectID, _ := result.LastInsertId()

	for _, img := range project.Images {
		_, err := config.DB.Exec(
			"INSERT INTO project_images (project_id, image_url) VALUES (?, ?)",
			projectID, img,
		)
		if err != nil {
			c.JSON(500, gin.H{"error": err.Error()})
			return
		}
	}

	c.JSON(200, gin.H{"message": "Project created"})
}

// 🔹 GET PROJECTS
func GetProjects(c *gin.Context) {

	rows, err := config.DB.Query("SELECT * FROM projects")
	if err != nil {
		c.JSON(500, gin.H{"error": err.Error()})
		return
	}
	defer rows.Close()

	var projects []models.Project

	for rows.Next() {
		var p models.Project

		rows.Scan(&p.ID, &p.Title, &p.Description, &p.Location, &p.CoverImage, &p.ProjectType)

		imgRows, _ := config.DB.Query("SELECT image_url FROM project_images WHERE project_id=?", p.ID)

		for imgRows.Next() {
			var img string
			imgRows.Scan(&img)
			p.Images = append(p.Images, img)
		}

		projects = append(projects, p)
	}

	c.JSON(200, projects)
}

// 🔹 DELETE PROJECT
func DeleteProject(c *gin.Context) {

	id := c.Param("id")

	_, err := config.DB.Exec("DELETE FROM projects WHERE id=?", id)
	if err != nil {
		c.JSON(500, gin.H{"error": err.Error()})
		return
	}

	c.JSON(200, gin.H{"message": "Deleted"})
}

// 🔹 UPDATE PROJECT
func UpdateProject(c *gin.Context) {
	id := c.Param("id")
	var project models.Project

	if err := c.ShouldBindJSON(&project); err != nil {
		c.JSON(400, gin.H{"error": err.Error()})
		return
	}

	// 1. Update main record
	_, err := config.DB.Exec(
		"UPDATE projects SET title=?, description=?, location=?, cover_image=?, project_type=? WHERE id=?",
		project.Title, project.Description, project.Location, project.CoverImage, project.ProjectType, id,
	)
	if err != nil {
		c.JSON(500, gin.H{"error": "Project update failed: " + err.Error()})
		return
	}

	// 2. Refresh images (simplest way: delete all and insert new)
	_, err = config.DB.Exec("DELETE FROM project_images WHERE project_id=?", id)
	if err != nil {
		c.JSON(500, gin.H{"error": "Failed to clear old images: " + err.Error()})
		return
	}

	for _, img := range project.Images {
		_, err := config.DB.Exec(
			"INSERT INTO project_images (project_id, image_url) VALUES (?, ?)",
			id, img,
		)
		if err != nil {
			c.JSON(500, gin.H{"error": "Failed to insert new image: " + err.Error()})
			return
		}
	}

	c.JSON(200, gin.H{"message": "Project updated successfully"})
}

// 🎥 CREATE VIDEO
func CreateVideo(c *gin.Context) {
	var video models.Video

	if err := c.ShouldBindJSON(&video); err != nil {
		c.JSON(400, gin.H{"error": err.Error()})
		return
	}

	_, err := config.DB.Exec(
		"INSERT INTO videos (title, description, video_url) VALUES (?, ?, ?)",
		video.Title, video.Description, video.VideoURL,
	)

	if err != nil {
		c.JSON(500, gin.H{"error": err.Error()})
		return
	}

	c.JSON(200, gin.H{"message": "Video added"})
}

// 🎥 GET VIDEOS
func GetVideos(c *gin.Context) {
	rows, _ := config.DB.Query("SELECT * FROM videos")
	defer rows.Close()

	var videos []models.Video

	for rows.Next() {
		var v models.Video
		rows.Scan(&v.ID, &v.Title, &v.Description, &v.VideoURL)
		videos = append(videos, v)
	}

	c.JSON(200, videos)
}

// 🎥 UPDATE VIDEO
func UpdateVideo(c *gin.Context) {
	id := c.Param("id")
	var video models.Video

	if err := c.ShouldBindJSON(&video); err != nil {
		c.JSON(400, gin.H{"error": err.Error()})
		return
	}

	_, err := config.DB.Exec(
		"UPDATE videos SET title=?, description=?, video_url=? WHERE id=?",
		video.Title, video.Description, video.VideoURL, id,
	)

	if err != nil {
		c.JSON(500, gin.H{"error": "Video update failed: " + err.Error()})
		return
	}

	c.JSON(200, gin.H{"message": "Video updated successfully"})
}

// 🎥 DELETE VIDEO
func DeleteVideo(c *gin.Context) {
	id := c.Param("id")

	_, err := config.DB.Exec("DELETE FROM videos WHERE id=?", id)
	if err != nil {
		c.JSON(500, gin.H{"error": err.Error()})
		return
	}

	c.JSON(200, gin.H{"message": "Video deleted"})
}
