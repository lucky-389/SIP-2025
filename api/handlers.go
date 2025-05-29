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

type updateInput struct {
	LicenseKey string `json:"licenseKey"`
}
type createInput struct {
	LicenseKey string `json:"licenseKey"`
	Domain string `json:"domain"`
}

func parseDomain(config *config.Config)(string, error) {

	token, _, err := jwt.NewParser().ParseUnverified(string(config.LicenseKey), jwt.MapClaims{})
    if err != nil {
        return "", fmt.Errorf("failed to parse token: %w", err)
    }
	claims, ok := token.Claims.(jwt.MapClaims)
	if !ok {
		return "", fmt.Errorf("invalid claims")
	}
	domain, ok := claims["domain"].(string)
	if !ok {
		return "", fmt.Errorf("domain not found in claims")
	}
	return domain, nil
}

func update_filePath(config *config.Config) {
	// Determine the folder based on the domain
	var folder string = config.Domain
	folder = strings.TrimPrefix(folder, "https://")
	if (strings.HasSuffix(folder, "cobrowse.sprinklr.com")) {
		folder = strings.TrimSuffix(folder, "cobrowse.sprinklr.com")
		folder = folder + "app1"
	} else {
		folder = strings.TrimSuffix(folder, ".sprinklr.com")
		folder = strings.TrimPrefix(folder, "cobrowse-")
	}
	config.FilePath = folder + "/values.yaml"
}

func CreatePartnerHandler(c *gin.Context) {
	fmt.Println("Creating new partner...")
	config, err := config.Load()
	if err != nil {
		c.JSON(500, gin.H{"error": "Failed to load configuration"})
		return
	}
	var input createInput
	err = c.ShouldBindJSON(&input)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	config.LicenseKey = input.LicenseKey
	config.Domain = input.Domain
	domain, err := parseDomain(&config)
	update_filePath(&config)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error parsing domain": err.Error()})
		return
	}
	if (domain != config.Domain) {
		fmt.Println((domain))
		fmt.Println((config.Domain))
		c.JSON(http.StatusBadRequest, gin.H{"error": "Domain in license key does not match the provided domain"})
		return
	}

	service.Create_partner(&config)
	c.JSON(http.StatusOK, gin.H{"message": "New partner created successfully"})
}

func UpdateLicenseHandler(c *gin.Context) {
	config, err := config.Load()
	if err != nil {
		c.JSON(500, gin.H{"error": "Failed to load configuration"})
		return
	}
	var input updateInput
	err = c.ShouldBindJSON(&input)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	config.LicenseKey = input.LicenseKey
	domain, err := parseDomain(&config)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error parsing domain": err.Error()})
		return
	}
	config.Domain = domain
	update_filePath(&config)
	service.Update_license(&config)
	c.JSON(http.StatusOK, gin.H{"message": "License key updated successfully"})
}