package routes

import (
	"architect-backend/controllers"
	"architect-backend/middleware"

	"github.com/gin-gonic/gin"
)

func SetupRoutes(r *gin.Engine) {
	// 🔓 Public GET APIs (High Priority)
	r.GET("/locations", controllers.GetLocation)
	r.GET("/location", controllers.GetLocation) // Added singular fallback
	r.GET("/profile", controllers.GetProfile)
	r.GET("/experiences", controllers.GetExperiences)
	r.GET("/feedbacks", controllers.GetFeedbacks)
	r.GET("/feedback", controllers.GetFeedbacks) // Fallback for singular
	r.GET("/about", controllers.GetAbout)
	r.GET("/home", controllers.GetHome)
	r.GET("/projects", controllers.GetProjects)
	r.GET("/videos", controllers.GetVideos)
	r.GET("/company-register", controllers.GetCompanyRegister)

	// 🔓 Public POST
	r.POST("/login", controllers.Login)
	r.POST("/register", controllers.Register)
	r.POST("/contact", controllers.CreateContact)

	// 🔐 Auth required
	protected := r.Group("/")
	protected.Use(middleware.AuthMiddleware())

	// 👑 Admin only
	admin := protected.Group("/")
	admin.Use(middleware.AdminOnly())

	// ✅ ALL dashboard APIs
	admin.POST("/home", controllers.CreateHome)
	admin.PUT("/home/:id", controllers.UpdateHome)
	admin.DELETE("/home/:id", controllers.DeleteHome)

	admin.POST("/upload", controllers.UploadFile)

	admin.POST("/project", controllers.CreateProject)
	admin.PUT("/project/:id", controllers.UpdateProject)
	admin.DELETE("/project/:id", controllers.DeleteProject)

	admin.POST("/video", controllers.CreateVideo)
	admin.PUT("/video/:id", controllers.UpdateVideo)
	admin.DELETE("/video/:id", controllers.DeleteVideo)

	admin.POST("/location", controllers.SaveLocation)
	admin.DELETE("/location", controllers.DeleteLocation)

	admin.POST("/feedback", controllers.CreateFeedback)
	admin.PUT("/feedback/:id", controllers.UpdateFeedback)
	admin.DELETE("/feedback/:id", controllers.DeleteFeedback)

	admin.POST("/about", controllers.SaveAbout)
	admin.POST("/profile", controllers.SaveProfile)

	admin.POST("/experience", controllers.CreateExperience)
	admin.PUT("/experience/:id", controllers.UpdateExperience)
	admin.DELETE("/experience/:id", controllers.DeleteExperience)

	admin.POST("/company-register", controllers.SaveCompanyRegister)
}
