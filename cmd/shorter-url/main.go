package main

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"

	shorterhttp "shorter-url/internal/handler/http"
	"shorter-url/internal/middleware"
	"shorter-url/internal/service"
	"shorter-url/internal/store"
)

func main() {
	godotenv.Load()

	r := gin.Default()

	// Health check
	r.GET("/healthz", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"status": "ok",
		})
	})

	// Store, service, and handler setup
	inMemoryStore := store.New()
	shortenerService := service.NewShortenerService(inMemoryStore)
	shortenerHandler := shorterhttp.NewShortenerHandler(shortenerService)

	// Routes
	r.POST("/api/shorten", shortenerHandler.ShortenURL)
	r.GET("/:code", shortenerHandler.Redirect)
	r.GET("/api/stats/:code", shortenerHandler.GetStats)

	// Authenticated route
	authed := r.Group("/api")
	authed.Use(middleware.Auth())
	{
		authed.DELETE("/:code", shortenerHandler.DeleteLink)
	}

	r.Run()
}
