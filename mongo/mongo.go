package mongo

import (
	"context"
	"fmt"
	"time"
	"project/config"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

type MongoDB struct {
	Url string `bson:"url"`
	Version int `bson:"version"`
}
type Redis struct {
	Url string `bson:"url"`
	Version int `bson:"version"`
	LastDbNoUsed int `bson:"LastDbNoUsed"`
}

func UpdateRedisMongo(config * config.Config) error {
	fmt.Println("Connecting to MongoDB for reading...")
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	uri := "mongodb+srv://girvarpatidar8955:eCoypzPCkQoAq3Lc@testcluster.nr48bck.mongodb.net/?retryWrites=true&w=majority&appName=TestCluster"

	client, err := mongo.Connect(ctx, options.Client().ApplyURI(uri))
	if (err != nil) {
		return fmt.Errorf("error connecting to MongoDB: %w", err)
	}

	err = client.Ping(ctx, nil)
	if (err != nil) {
		return fmt.Errorf("error pinging MongoDB: %w", err)
	}

	// Getting the MongoDB URL with the highest version 
	collection := client.Database("test").Collection("mongourls")
	// iterate through all the mongos struct and set the config.MongoDB with the highest version
	var mongoUrl string
	var maxVersion int
	cursor, err := collection.Find(ctx, bson.M{})
	if (err != nil) {
		return fmt.Errorf("error querying MongoDB: %w", err)
	}
	defer cursor.Close(ctx)
	for (cursor.Next(ctx)) {
		var mongoDB MongoDB
		err := cursor.Decode(&mongoDB)
		if (err != nil) {
			return fmt.Errorf("error decoding MongoDB: %w", err)
		}
		if (mongoDB.Version > maxVersion) {
			maxVersion = mongoDB.Version
			mongoUrl = mongoDB.Url
		}
	}
	err = cursor.Err()
	if (err != nil) {
		return fmt.Errorf("error iterating through MongoDB cursor: %w", err)
	}
	config.MongoDB = mongoUrl

	// Getting the Redis URL with the highest version
	collection = client.Database("test").Collection("redisurls")
	// iterate through all the redis struct and set the config.RedisUrl with the highest version
	var redisUrl string
	var maxVersionRedis int
	var lastredisDbNo int
	cursor, err = collection.Find(ctx, bson.M{})
	if (err != nil) {
		return fmt.Errorf("error querying MongoDB: %w", err)
	}
	defer cursor.Close(ctx)
	for (cursor.Next(ctx)) {
		var redis Redis
		err := cursor.Decode(&redis)
		if (err != nil) {
			return fmt.Errorf("error decoding MongoDB: %w", err)
		}
		if (redis.Version > maxVersionRedis) {
			maxVersionRedis = redis.Version
			redisUrl = redis.Url
			lastredisDbNo = redis.LastDbNoUsed
			fmt.Println("Found Redis URL:", redisUrl, "with version:", redis.Version, "and LastDbNoUsed:", redis.LastDbNoUsed)
		}
	}
	fmt.Println("Max Redis Version:", maxVersionRedis, "Last DB No Used:", lastredisDbNo, "Redis Url:", redisUrl)
	err = cursor.Err()
	if (err != nil) {
		return fmt.Errorf("error iterating through MongoDB cursor: %w", err)
	}
	// incrementing the dbNo by 1 for the selected redis url and version in db
	collection = client.Database("test").Collection("redisurls")
	filter := bson.M{"url": redisUrl, "version": maxVersionRedis, "LastDbNoUsed": lastredisDbNo}
	update := bson.M{"$inc": bson.M{"LastDbNoUsed": 1}}
	_, err = collection.UpdateOne(ctx, filter, update)
	if (err != nil) {
		return fmt.Errorf("error updating Redis dbNo: %w", err)
	}
	config.RedisUrl = redisUrl
	config.RedisDBNo = lastredisDbNo + 1

	err = client.Disconnect(ctx)
	if (err != nil) {
		return fmt.Errorf("error disconnecting from MongoDB: %w", err)
	}

	fmt.Println("Connected to MongoDB for reading and updated Redis and MongoDB URLs successfully.")
	
	return nil
}
