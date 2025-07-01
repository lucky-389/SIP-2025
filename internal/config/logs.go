package config

import (
	"context"
	"go.mongodb.org/mongo-driver/bson"
)

// write logs to MongoDB
func WriteLogToMongoDB(cfg *Config, logMessage string, err string) {
	logCollection := cfg.MongoClient.Database(cfg.MongoDbName).Collection(cfg.CobrowseLogsCollection)

	logEntry := bson.M{
		"jobId":     cfg.JobId,
		"status":    logMessage,
		"error":     err,
	}

	logCollection.InsertOne(context.Background(), logEntry)

}