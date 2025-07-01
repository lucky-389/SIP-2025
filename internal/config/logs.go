package config

import (
	"context"
	"fmt"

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

//  updates the DNS triggering status in the MongoDB collection
func UpdateDnsTriggering(cfg *Config, ctx context.Context) error {

	logCollection := cfg.MongoClient.Database(cfg.MongoDbName).Collection(cfg.CobrowseLogsCollection)
	_, err := logCollection.UpdateOne(
		ctx,
		bson.M{"jobId": cfg.JobId},
		bson.A{
			bson.M{
				"$set": bson.M{
					"status": bson.M{
						"$concat": bson.A{"$status", "\nDNS mapping is successful"},
					},
					"dnsTriggering": true,
				},
			},
		},
	)
	if (err != nil) {
		return fmt.Errorf("failed to update DNS triggering status: %w", err)
	}

	return nil
}