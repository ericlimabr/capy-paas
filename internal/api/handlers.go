package api

import (
	"capy/internal/database"
	container "capy/internal/orchestrator"
	"log"
	"net/http"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func EnlistApplications(c *gin.Context, db *gorm.DB) {
	repo := database.NewSQLiteRepository(db)
	apps, err := repo.ListAll()
	if err != nil {
		c.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{"error": "Database failed: " + err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"applications": apps})
}

type DeployAppRequest struct {
	Name   string `json:"name" binding:"required"`
	Image  string `json:"image" binding:"required"`
	Domain string `json:"domain"`
	Port   int    `json:"port" binding:"required"`
}

func DeployApplication(c *gin.Context, db *gorm.DB) {
	var input DeployAppRequest
	if err := c.ShouldBindJSON(&input); err != nil {
		c.AbortWithStatusJSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	app := database.App{
		Name:   input.Name,
		Image:  input.Image,
		Domain: input.Domain,
		Port:   input.Port,
		Status: "deploying",
	}

	repo := database.NewSQLiteRepository(db)
	err := repo.Save(&app)
	if err != nil {
		log.Printf("Error saving app: %s", err)
	}

	savedApp, _ := repo.FindByName(app.Name)

	_, err = container.DeployDockerApplication(savedApp)
	if err != nil {
		c.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{"error": "Docker failed: " + err.Error()})
		return
	}

	repo.ChangeStatus(app.Name, "running")
	log.Printf("Application %s is running", app.Name)

	c.JSON(http.StatusOK, gin.H{"message": "deployed", "status": "running"})
}

func StopApplication(c *gin.Context, db *gorm.DB) {
	appName := c.Param("name")
	if appName == "" {
		c.AbortWithStatusJSON(http.StatusBadRequest, gin.H{"error": "Param name is mandatory"})
		return
	}

	err := container.StopDockerApplication(appName)
	if err != nil {
		c.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{"error": "Docker failed: " + err.Error()})
		return
	}

	repo := database.NewSQLiteRepository(db)
	err = repo.ChangeStatus(appName, "stopped")
	if err != nil {
		c.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{"error": "Database failed: " + err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "stopped", "status": "stopped"})
}

func RestartApplication(c *gin.Context, db *gorm.DB) {
	appName := c.Param("name")
	if appName == "" {
		c.AbortWithStatusJSON(http.StatusBadRequest, gin.H{"error": "Param name is mandatory"})
		return
	}

	err := container.RestartDockerApplication(appName)
	if err != nil {
		c.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{"error": "Docker failed: " + err.Error()})
		return
	}

	repo := database.NewSQLiteRepository(db)
	err = repo.ChangeStatus(appName, "running")
	if err != nil {
		c.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{"error": "Database failed: " + err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "restarted", "status": "running"})
}
