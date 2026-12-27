package routes

import (
    "github.com/gin-gonic/gin"

    "github.com/AyushRaj-10/devdeploy/Server/internal/handlers"
    "github.com/AyushRaj-10/devdeploy/Server/internal/services"
)

func SetupRouter() *gin.Engine {
    router := gin.Default()

    healthService := services.NewHealthService()
    healthHandler := handlers.NewHealthHandler(healthService)

    router.GET("/", healthHandler.GetRoot)
    router.GET("/health", healthHandler.GetHealth)
    router.GET("/version", healthHandler.GetVersion)

    return router
}