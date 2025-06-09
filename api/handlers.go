package api

import (
	"fmt"
	"strings"
	"project/config"
	"project/service"
	"net/http"
	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v4"
)


type Input struct {
	LicenseKey string `json:"licenseKey"`
	Domain string `json:"domain"`
}

func validateDomain(config *config.Config)(error) {

	token, _, err := jwt.NewParser().ParseUnverified(string(config.LicenseKey), jwt.MapClaims{})
    if (err != nil) {
        return fmt.Errorf("failed to parse license key: %v", err)
    }
	claims, ok := token.Claims.(jwt.MapClaims)
	if (!ok) {
		return fmt.Errorf("failed to parse claims from license key")
	}
	domain, ok := claims["domain"].(string)
	if (!ok) {
		return fmt.Errorf("domain not found in license key claims")
	}
	if (domain != config.Domain) {
		return fmt.Errorf("domain in license key does not match the provided domain")
	}
	return nil
}

func setFilePath(config *config.Config) (error) {
	// Determine the folder based on the domain
	var folder string = config.Domain
	if (strings.HasPrefix(folder, "https://")) {
		folder = strings.TrimPrefix(folder, "https://")
	}

	if (strings.HasSuffix(folder, "cobrowse.sprinklr.com")) {
		folder = strings.TrimSuffix(folder, "cobrowse.sprinklr.com")
		folder = folder + "app1"
	} else if (strings.HasSuffix(folder, ".sprinklr.com") && strings.HasPrefix(folder, "cobrowse-")) {
		folder = strings.TrimSuffix(folder, ".sprinklr.com")
		folder = strings.TrimPrefix(folder, "cobrowse-")
	} else {
		
		return fmt.Errorf("invalid domain")
	}
	config.ReleaseName = folder
	config.FilePath = "releases/" + folder + "/values.yaml"

	return nil
}

func CreatePartnerHandler(c *gin.Context) {
	fmt.Println("Creating new partner...")
	config := config.Load()

	var input Input
	err := c.ShouldBindJSON(&input)
	if (err != nil) {
		c.JSON(http.StatusBadRequest, gin.H{"error parsing input": err.Error()})
		return
	}
	// Validate the input
	config.LicenseKey = input.LicenseKey
	config.Domain = input.Domain
	err = validateDomain(&config)
	if (err != nil) {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	err = setFilePath(&config)
	if (err != nil) {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	err = service.Create_partner(&config)
	if (err != nil) {
		c.JSON(http.StatusInternalServerError, gin.H{"error": fmt.Sprintf("Failed to create partner: %v", err)})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "New partner created successfully"})
}

func UpdateLicenseHandler(c *gin.Context) {
	config := config.Load()

	var input Input
	err := c.ShouldBindJSON(&input)
	if (err != nil) {
		c.JSON(http.StatusBadRequest, gin.H{"error parsing input": err.Error()})
		return
	}
	// Validate the input
	config.LicenseKey = input.LicenseKey
	config.Domain = input.Domain
	err = validateDomain(&config)
	if (err != nil) {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	err = setFilePath(&config)
	if (err != nil) {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	err = service.Update_license(&config)
	if (err != nil) {
		c.JSON(http.StatusInternalServerError, gin.H{"error": fmt.Sprintf("Failed to update license key: %v", err)})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "License key updated successfully"})
}