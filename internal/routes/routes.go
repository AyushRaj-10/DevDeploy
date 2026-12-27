package routes

import (
	"github.com/AyushRaj-10/devdeploy/Server/internal/handlers"
	"github.com/AyushRaj-10/devdeploy/Server/internal/services"
	"github.com/gin-gonic/gin"
)

// SetupRouter configures all application routes and returns the Gin engine.
func SetupRouter(projectHandler *handlers.ProjectHandler) *gin.Engine {
	router := gin.Default()

	healthService := services.NewHealthService()
	healthHandler := handlers.NewHealthHandler(healthService)

	router.GET("/", healthHandler.GetRoot)
	router.GET("/health", healthHandler.GetHealth)
	router.GET("/version", healthHandler.GetVersion)

	if projectHandler != nil {
		v1 := router.Group("/api/v1")
		{
			projects := v1.Group("/projects")
			{
				projects.POST("", projectHandler.CreateProject)
				projects.GET("", projectHandler.GetAllProjects)
				projects.GET("/:id", projectHandler.GetProjectByID)
				projects.PUT("/:id", projectHandler.UpdateProject)
				projects.DELETE("/:id", projectHandler.DeleteProject)
			}
		}
	}

	return router
}
