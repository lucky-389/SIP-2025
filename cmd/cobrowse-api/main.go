package main

import (
	// "context"
	"log"
	// "net/http"
	// "os"         // For os.LookupEnv and os.Interrupt signal handling
	// "os/signal"  // For os.Interrupt signal handling
	// "syscall"    // For syscall.SIGTERM signal handling
	"time"

	"project/internal/api"
	// "project/internal/config" // Alias config package to config
	"github.com/gin-gonic/gin"
	// "go.mongodb.org/mongo-driver/mongo" // Import mongo driver

	"github.com/gin-contrib/cors"
)

// func initApp() (*config.Config, *mongo.Client, error) {
// 	// Read environment variables
// 	mongoUri := os.Getenv("cobrowse_mongo_uri")
// 	mongoDbName := os.Getenv("cobrowse_mongo_db_name")
// 	cobrowseMongoDbUrlCollection := os.Getenv("cobrowse_mongo_db_url_collection")
// 	cobrowseRedisUrlCollection := os.Getenv("cobrowse_redis_url_collection")
// 	cobrowseConfigCollection := os.Getenv("cobrowse_config_collection")

// 	// Populate a base Config struct with env vars
// 	appConfig := &config.Config{
// 		MongoDBUri:                   mongoUri,
// 		MongoDbName:                  mongoDbName,
// 		CobrowseMongoDbUrlCollection: cobrowseMongoDbUrlCollection,
// 		CobrowseRedisUrlCollection:   cobrowseRedisUrlCollection,
// 		CobrowseConfigCollection:     cobrowseConfigCollection,
// 	}

// 	// Establish a persistent MongoDB connection using the URI from appConfig
// 	ctx, mongoConnectCancel := context.WithTimeout(context.Background(), 30*time.Second)
// 	defer mongoConnectCancel()

// 	mongoClient, err := config.NewMongoClient(ctx, appConfig.MongoDBUri)
// 	if (err != nil) {
// 		return nil, nil, err
// 	}

// 	appConfig.MongoClient = mongoClient
// 	appConfig.MongoDBUri = mongoUri
// 	appConfig.MongoDbName = mongoDbName
// 	appConfig.CobrowseMongoDbUrlCollection = cobrowseMongoDbUrlCollection
// 	appConfig.CobrowseRedisUrlCollection = cobrowseRedisUrlCollection
// 	appConfig.CobrowseConfigCollection = cobrowseConfigCollection		

// 	return appConfig, mongoClient, nil
// }

func main() {
	log.Println("Starting the server...")

	// Initialize the application
	// appConfig, mongoClient, err := initApp()
	// if (err != nil) {
	// 	log.Printf("Failed to initialize app: %v", err)
	// }

	// Set up graceful shutdown
	// quit := make(chan os.Signal, 1)
	// signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)

	// go func() {
	// 	<-quit
	// 	log.Println("Shutting down server...")

	// 	disconnectCtx, disconnectCancel := context.WithTimeout(context.Background(), 10*time.Second)
	// 	defer disconnectCancel()

	// 	err := mongoClient.Disconnect(disconnectCtx)
	// 	if (err != nil) {
	// 		log.Printf("Error disconnecting MongoDB client during shutdown: %v", err)
	// 	} else {
	// 		log.Println("MongoDB client disconnected gracefully.")
	// 	}

	// 	os.Exit(0)
	// }()

	// Initialize the API handler with the loaded configuration
	// apiHandler := api.NewHandler(appConfig)

	router := gin.Default()

	// Configure CORS middleware
	router.Use(cors.New(cors.Config{
		AllowOrigins:     []string{"*"}, // Be specific in production
		AllowMethods:     []string{"GET", "POST", "PUT", "PATCH", "DELETE", "OPTIONS"},
		AllowHeaders:     []string{"Origin", "Content-Type", "Accept", "Authorization"},
		ExposeHeaders:    []string{"Content-Length"},
		AllowCredentials: true,
		MaxAge:           12 * time.Hour,
	}))

	// New partner creation endpoint
	router.POST("/cobrowse-setup-for-partner", api.SetupPartnerHandler)
	// License key update endpoint
	router.POST("/license-update-for-partner", api.UpdateLicenseHandler)
	// Start the server
	router.Run(":8080")
	log.Println("Server is running on port 8080")
}