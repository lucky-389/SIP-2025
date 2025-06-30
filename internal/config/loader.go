package config

import (
	"context"
	"fmt"
	"log"
	"time"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

func NewMongoClient(ctx context.Context, uri string) (*mongo.Client, error) {

	log.Println("Attempting to establish persistent MongoDB connection...")
	client, err := mongo.Connect(ctx, options.Client().ApplyURI(uri))
	if err != nil {
		return nil, fmt.Errorf("failed to connect to MongoDB: %w", err)
	}

	// Ping the MongoDB server to ensure the connection is established and healthy
	err = client.Ping(ctx, nil)
	if err != nil {
		// If ping fails, ensure client is disconnected before returning error
		disconnectErr := client.Disconnect(ctx)
		if disconnectErr != nil {
			log.Printf("warning: failed to disconnect MongoDB client after ping failure: %v\n", disconnectErr)
		}
		return nil, fmt.Errorf("failed to ping MongoDB: %w", err)
	}

	log.Println("Persistent MongoDB connection established.")
	return client, nil
}

// fetches the latest Cobrowse MongoDB URL from the database.
func loadCobrowseMongoURL(cfg *Config, ctx context.Context) error {

	mongoUrlCollection := cfg.MongoClient.Database(cfg.MongoDbName).Collection(cfg.CobrowseMongoDbUrlCollection)
	var resultMongo struct {
		URL     string `bson:"url"`
		Version int    `bson:"version"`
	}
	err := mongoUrlCollection.FindOne(ctx, bson.M{}, options.FindOne().SetSort(bson.D{{Key: "version", Value: -1}})).Decode(&resultMongo)
	if err != nil {
		return fmt.Errorf("error querying MongoDB URL: %w", err)
	}
	cfg.CobrowseMongoDbUrl = resultMongo.URL

	return nil
}

// fetches the latest Redis URL, increments the last redis database number used by 1
func loadAndUpdateCobrowseRedisURL(cfg *Config, ctx context.Context) error {

	redisUrlCollection := cfg.MongoClient.Database(cfg.MongoDbName).Collection(cfg.CobrowseRedisUrlCollection)
	var resultRedis struct {
		URL           string `bson:"url"`
		Version       int    `bson:"version"`
		LastRedisDbNo int    `bson:"lastDbNoUsed"`
	}
	err := redisUrlCollection.FindOne(ctx, bson.M{}, options.FindOne().SetSort(bson.D{{Key: "version", Value: -1}})).Decode(&resultRedis)
	if err != nil {
		return fmt.Errorf("error querying Redis URL: %w", err)
	}
	cfg.CobrowseRedisUrl = resultRedis.URL
	cfg.CobrowseRedisDbNo = resultRedis.LastRedisDbNo + 1

	// find and update the lastRedisDbNoUsed in MongoDB
	resultRedis.LastRedisDbNo++
	_, err = redisUrlCollection.UpdateOne(ctx, bson.M{"url": resultRedis.URL}, bson.M{"$set": bson.M{"lastDbNoUsed": resultRedis.LastRedisDbNo}})
	if err != nil {
		return fmt.Errorf("error updating Redis URL in MongoDB: %w", err)
	}

	return nil
}

// fetches configurations used to interact with gilab and kubernetes
func loadSystemConfig(cfg *Config, ctx context.Context) error {

	cobrowseConfigCollection := cfg.MongoClient.Database(cfg.MongoDbName).Collection(cfg.CobrowseConfigCollection)
	var resultConfig struct {
		GitlabAccessToken   string `bson:"gitlabAccessToken"`
		GitlabProjectID     string `bson:"gitlabProjectId"`
		GitlabBranchName    string `bson:"gitlabBranchName"`
		GitlabBaseUrl       string `bson:"gitlabBaseUrl"`
		GitlabFilePath      string `bson:"gitlabFilePath"`
		HelmChartPath       string `bson:"helmChartPath"`
		K8sClusterNamespace string `bson:"k8sClusterNamespace"`
	}
	err := cobrowseConfigCollection.FindOne(ctx, bson.M{}).Decode(&resultConfig)
	if err != nil {
		return fmt.Errorf("error querying Cobrowse system configuration from MongoDB: %w", err)
	}
	cfg.GitlabAccessToken = resultConfig.GitlabAccessToken
	cfg.GitlabProjectID = resultConfig.GitlabProjectID
	cfg.GitlabBranchName = resultConfig.GitlabBranchName
	cfg.GitlabBaseUrl = resultConfig.GitlabBaseUrl
	cfg.GitlabFilePath = resultConfig.GitlabFilePath
	cfg.HelmChartPath = resultConfig.HelmChartPath
	cfg.K8sClusterNamespace = resultConfig.K8sClusterNamespace

	return nil
}

func LoadDeploymentConfigs(cfg *Config) error {

	// Create a context with a timeout of 10s for MongoDB operations
	ctx, cancel := context.WithTimeout(context.Background(), 120*time.Second)
	defer cancel()

	// Load mongo URL
	err := loadCobrowseMongoURL(cfg, ctx)
	if err != nil {
		return fmt.Errorf("failed to load Cobrowse MongoDB URL: %w", err)
	}

	// Load and update Redis URL
	err = loadAndUpdateCobrowseRedisURL(cfg, ctx)
	if err != nil {
		return fmt.Errorf("failed to load and update Cobrowse Redis URL: %w", err)
	}

	// Load system configuration
	err = loadSystemConfig(cfg, ctx)
	if err != nil {
		return fmt.Errorf("failed to load system configuration: %w", err)
	}

	return nil
}

// LoadBaseConfigs loads only the essential system configurations, used to update values.yaml file
func LoadBaseConfigs(cfg *Config) error {

	// Create a context with a timeout of 10s for MongoDB operations
	ctx, cancel := context.WithTimeout(context.Background(), 120*time.Second)
	defer cancel()

	// Load system configuration
	err := loadSystemConfig(cfg, ctx)
	if err != nil {
		return fmt.Errorf("failed to load system configuration: %w", err)
	}

	return nil
}


// write logs to MongoDB
func WriteLogToMongoDB(cfg *Config, logMessage string) error {
	logCollection := cfg.MongoClient.Database(cfg.MongoDbName).Collection("logs")

	logEntry := bson.M{
		"message":   logMessage,
		"timestamp": time.Now(),
	}

	_, err := logCollection.InsertOne(context.Background(), logEntry)
	if (err != nil) {
		return fmt.Errorf("failed to write log to MongoDB: %w", err)
	}

	return nil
}