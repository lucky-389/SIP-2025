package api

import (
	"fmt"
	"log"
	"context"
	"time"

	"project/internal/config"
	"project/internal/service"

	"net/http"

	"github.com/gin-gonic/gin"
)

// type Handler struct {
//     AppConfig *config.Config // This holds your shared configuration and MongoDB client
// }

// func NewHandler(appConfig *config.Config) (*Handler) {
//     return &Handler {
//         AppConfig: appConfig,
//     }
// }

func SetupPartnerHandler(c *gin.Context) {

	log.Println("Creating new partner...")

	// Parsing the input JSON
	var redApiInput struct {
		LicenseKey string `json:"licenseKey" binding:"required"`
		Domain     string `json:"domain" binding:"required"`
		PartnerId  string `json:"partnerId"`
	}
	err := c.ShouldBindJSON(&redApiInput)
	if (err != nil) {
		c.JSON(http.StatusBadRequest, gin.H{"error parsing input": err.Error()})
		return
	}

	// creating new context
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	// Creating a new config instance from the input
	// config contains all the necessary configurations required for the partner setup
	cfg := config.NewConfigFromInput(redApiInput.LicenseKey, redApiInput.Domain, redApiInput.PartnerId)

	cfg.MongoClient, err  = config.NewMongoClient(ctx, cfg.MongoDBUri)
	if (err != nil) {
		c.JSON(http.StatusInternalServerError, gin.H{"error": fmt.Sprintf("Failed to connect to MongoDB: %v", err)})
		return
	}

	// cfg.MongoClient = h.AppConfig.MongoClient
	// cfg.MongoDBUri = h.AppConfig.MongoDBUri
	// cfg.MongoDbName = h.AppConfig.MongoDbName
	// cfg.CobrowseMongoDbUrlCollection = h.AppConfig.CobrowseMongoDbUrlCollection
	// cfg.CobrowseRedisUrlCollection = h.AppConfig.CobrowseRedisUrlCollection
	// cfg.CobrowseConfigCollection = h.AppConfig.CobrowseConfigCollection
	// Loading the configurations
	err = config.LoadDeploymentConfigs(&cfg)
	if (err != nil) {
		c.JSON(http.StatusInternalServerError, gin.H{"error": fmt.Sprintf("Failed to load deployment configs: %v", err)})
		return
	}

	// Creating a new partner
	err = service.SetupPartner(&cfg)
	if (err != nil) {
		c.JSON(http.StatusInternalServerError, gin.H{"error": fmt.Sprintf("Failed to create partner: %v", err)})
		return
	}

	// disconnect the MongoDB client
	err = cfg.MongoClient.Disconnect(ctx)
	if (err != nil) {
		c.JSON(http.StatusInternalServerError, gin.H{"error": fmt.Sprintf("Failed to disconnect MongoDB client: %v", err)})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "New partner created successfully"})
}

func UpdateLicenseHandler(c *gin.Context) {
	log.Println("Updating license key...")

	// Parsing the input JSON
	var redApiInput struct {
		LicenseKey string `json:"licenseKey" binding:"required"`
		Domain     string `json:"domain" binding:"required"`
	}
	err := c.ShouldBindJSON(&redApiInput)
	if (err != nil) {
		c.JSON(http.StatusBadRequest, gin.H{"error parsing input": err.Error()})
		return
	}

	// creating new context
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	// Creating a new config instance from the input
	cfg := config.NewConfigFromInput(redApiInput.LicenseKey, redApiInput.Domain, "")

	cfg.MongoClient, err  = config.NewMongoClient(ctx, cfg.MongoDBUri)
	if (err != nil) {
		c.JSON(http.StatusInternalServerError, gin.H{"error": fmt.Sprintf("Failed to connect to MongoDB: %v", err)})
		return
	}

	// transfer the environment variables to the config
	// cfg.MongoClient = h.AppConfig.MongoClient
	// cfg.MongoDbName = h.AppConfig.MongoDbName
	// cfg.CobrowseMongoDbUrlCollection = h.AppConfig.CobrowseMongoDbUrlCollection
	// cfg.CobrowseRedisUrlCollection = h.AppConfig.CobrowseRedisUrlCollection
	// cfg.CobrowseConfigCollection = h.AppConfig.CobrowseConfigCollection
	// Loading the configurations
	err = config.LoadBaseConfigs(&cfg)
	if (err != nil) {
		c.JSON(http.StatusInternalServerError, gin.H{"error": fmt.Sprintf("Failed to load base configs: %v", err)})
		return
	}

	err = service.UpdateLicense(&cfg)
	if ((err != nil)) {
		c.JSON(http.StatusInternalServerError, gin.H{"error": fmt.Sprintf("Failed to update license key: %v", err)})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "License key updated successfully"})
}
