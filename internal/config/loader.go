package config

import (
	"context"
	"fmt"
	"time"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

func NewMongoClient(ctx context.Context, uri string) (*mongo.Client, error) {

	client, err := mongo.Connect(ctx, options.Client().ApplyURI(uri))
	if err != nil {
		return nil, fmt.Errorf("failed to connect to MongoDB: %w", err)
	}

	err = client.Ping(ctx, nil)
	if err != nil {
		client.Disconnect(ctx)
		return nil, fmt.Errorf("failed to ping MongoDB: %w", err)
	}

	return client, nil
}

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

	resultRedis.LastRedisDbNo++
	_, err = redisUrlCollection.UpdateOne(ctx, bson.M{"url": resultRedis.URL}, bson.M{"$set": bson.M{"lastDbNoUsed": resultRedis.LastRedisDbNo}})
	if err != nil {
		return fmt.Errorf("error updating Redis URL in MongoDB: %w", err)
	}

	return nil
}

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

	ctx, cancel := context.WithTimeout(context.Background(), 600*time.Second)
	defer cancel()

	err := loadCobrowseMongoURL(cfg, ctx)
	if err != nil {
		return fmt.Errorf("failed to load Cobrowse MongoDB URL: %w", err)
	}

	err = loadAndUpdateCobrowseRedisURL(cfg, ctx)
	if err != nil {
		return fmt.Errorf("failed to load and update Cobrowse Redis URL: %w", err)
	}

	err = loadSystemConfig(cfg, ctx)
	if err != nil {
		return fmt.Errorf("failed to load system configuration: %w", err)
	}

	return nil
}

// LoadBaseConfigs loads only the essential system configurations, used to update values.yaml file
func LoadBaseConfigs(cfg *Config) error {

	ctx, cancel := context.WithTimeout(context.Background(), 600*time.Second)
	defer cancel()

	err := loadSystemConfig(cfg, ctx)
	if err != nil {
		return fmt.Errorf("failed to load system configuration: %w", err)
	}

	return nil
}
