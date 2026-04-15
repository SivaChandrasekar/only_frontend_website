package routes

import (
	"architect-backend/controllers"

	"architect-backend/middleware"

	"github.com/gin-gonic/gin"
)

func SetupRoutes(r *gin.Engine) {

	// // 🔓 Public
	// r.POST("/login", controllers.Login)
	// r.POST("/register", controllers.Register)

	// // 🔐 Protected
	// protected := r.Group("/")
	// protected.Use(middleware.AuthMiddleware())

	// protected.POST("/home", controllers.CreateHome)
	// protected.PUT("/home/:id", controllers.UpdateHome)
	// protected.DELETE("/home/:id", controllers.DeleteHome)
	// protected.POST("/upload", controllers.UploadFile)
	// protected.POST("/project", controllers.CreateProject)
	// protected.DELETE("/project/:id", controllers.DeleteProject)

	// protected.POST("/video", controllers.CreateVideo)
	// protected.DELETE("/video/:id", controllers.DeleteVideo)
	// // 🔐 Protected
	// protected.POST("/location", controllers.SaveLocation)
	// protected.DELETE("/location", controllers.DeleteLocation)

	// protected.POST("/feedback", controllers.CreateFeedback)
	// protected.PUT("/feedback/:id", controllers.UpdateFeedback)
	// protected.DELETE("/feedback/:id", controllers.DeleteFeedback)
	// protected.POST("/about", controllers.SaveAbout)
	// protected.POST("/profile", controllers.SaveProfile)

	// protected.POST("/experience", controllers.CreateExperience)
	// protected.PUT("/experience/:id", controllers.UpdateExperience)
	// protected.DELETE("/experience/:id", controllers.DeleteExperience)

	// // GET can be 🔓 public if needed
	// r.GET("/location", controllers.GetLocation)

	// r.GET("/profile", controllers.GetProfile)
	// r.GET("/experiences", controllers.GetExperiences)

	// r.GET("/feedbacks", controllers.GetFeedbacks)
	// r.GET("/about", controllers.GetAbout)

	// r.GET("/home", controllers.GetHome)
	// r.GET("/projects", controllers.GetProjects)
	// r.GET("/videos", controllers.GetVideos)

	// // 🔐 Auth required
	// protected = r.Group("/")
	// protected.Use(middleware.AuthMiddleware())

	// // 👑 Admin only
	// admin := protected.Group("/")
	// admin.Use(middleware.AdminOnly())

	// admin.POST("/project", controllers.CreateProject)
	// admin.DELETE("/project/:id", controllers.DeleteProject)

	// 🔓 Public
	r.POST("/login", controllers.Login)
	r.POST("/register", controllers.Register)

	// 🔐 Auth required
	protected := r.Group("/")
	protected.Use(middleware.AuthMiddleware())

	// 👑 Admin only
	admin := protected.Group("/")
	admin.Use(middleware.AdminOnly())

	// ✅ ALL dashboard APIs go here (ONLY ONCE)
	admin.POST("/home", controllers.CreateHome)
	admin.PUT("/home/:id", controllers.UpdateHome)
	admin.DELETE("/home/:id", controllers.DeleteHome)

	admin.POST("/upload", controllers.UploadFile)

	admin.POST("/project", controllers.CreateProject)
	admin.DELETE("/project/:id", controllers.DeleteProject)

	admin.POST("/video", controllers.CreateVideo)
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

	// 🔓 Public GET APIs
	r.GET("/location", controllers.GetLocation)
	r.GET("/profile", controllers.GetProfile)
	r.GET("/experiences", controllers.GetExperiences)
	r.GET("/feedbacks", controllers.GetFeedbacks)
	r.GET("/about", controllers.GetAbout)
	r.GET("/home", controllers.GetHome)
	r.GET("/projects", controllers.GetProjects)
	r.GET("/videos", controllers.GetVideos)
}
