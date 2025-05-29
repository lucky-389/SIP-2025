package main

import (
	"fmt"
	"project/api"
	"github.com/gin-gonic/gin"
)

func main() {
	fmt.Println("Starting the server...")
	// config := config.Load()
	router := gin.Default()
	// New partner creation endpoint
	router.POST("/create-partner", api.CreatePartnerHandler)
	// License key update endpoint
	router.POST("/update-license", api.UpdateLicenseHandler)
	// Start the server
	router.Run(":8080")
	fmt.Println("Server is running on port 8080")
}