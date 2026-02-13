package main

import (
	"capy/internal/api"
	"capy/internal/database"
	"log"
	"os"
	"time"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
)

func main() {
	if os.Getenv("GO_ENV") != "production" {
		if err := godotenv.Load(); err != nil {
			log.Printf("warning: no .env file found, relying on actual env vars")
		}
	}

	db := database.InitDB() // Connects to SQLite

	router := gin.Default()
	router.Use(cors.New(cors.Config{
		AllowOrigins:     []string{"*"},
		AllowMethods:     []string{"GET", "POST", "PUT", "DELETE"},
		AllowHeaders:     []string{"Origin", "Content-Type", "Authorization"},
		ExposeHeaders:    []string{"Content-Length"},
		AllowCredentials: true,
		MaxAge:           12 * time.Hour,
	}))

	router.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"status":  "ok",
			"version": "0.1.0",
			"uptime":  "up",
		})
	})

	standardRouter := router.Group("/api/v1")

	applicationRouter := standardRouter.Group("/app")
	applicationRouter.GET("/list", func(c *gin.Context) { api.EnlistApplications(c, db) })
	applicationRouter.POST("/deploy", func(c *gin.Context) { api.DeployApplication(c, db) })
	applicationRouter.PUT("/stop/:name", func(c *gin.Context) { api.StopApplication(c, db) })
	applicationRouter.PUT("/start/:name", func(c *gin.Context) { api.RestartApplication(c, db) })

	router.Run()
}
