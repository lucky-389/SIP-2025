// mongo_update_test.go
package mongo

import (
    "context"
    "testing"
    "time"

    "project/config" // import your config package

    "go.mongodb.org/mongo-driver/bson"
    "go.mongodb.org/mongo-driver/mongo"
    "go.mongodb.org/mongo-driver/mongo/options"
)

// seedMongoURLs clears and populates the "mongourls" collection with two versions.
func seedMongoURLs(t *testing.T, client *mongo.Client) {
    col := client.Database("test").Collection("mongourls")

    // 1. Clear any existing documents
    if _, err := col.DeleteMany(context.Background(), bson.M{}); err != nil {
        t.Fatalf("failed to clear mongourls: %v", err)
    }

    // 2. Insert two documents with different versions
    docs := []interface{}{
        MongoDB{Url: "mongodb://old-url", Version: 1},
        MongoDB{Url: "mongodb://new-url", Version: 2},
    }
    if _, err := col.InsertMany(context.Background(), docs); err != nil {
        t.Fatalf("failed to seed mongourls: %v", err)
    }
}

// seedRedisURLs clears and populates the "redisurls" collection with two versions.
func seedRedisURLs(t *testing.T, client *mongo.Client) {
    col := client.Database("test").Collection("redisurls")

    // 1. Clear any existing documents
    if _, err := col.DeleteMany(context.Background(), bson.M{}); err != nil {
        t.Fatalf("failed to clear redisurls: %v", err)
    }

    // 2. Insert two documents with different versions and LastDbNoUsed
    docs := []interface{}{
        Redis{Url: "redis://old-redis", Version: 1, LastDbNoUsed: 5},
        Redis{Url: "redis://new-redis", Version: 2, LastDbNoUsed: 10},
    }
    if _, err := col.InsertMany(context.Background(), docs); err != nil {
        t.Fatalf("failed to seed redisurls: %v", err)
    }
}

func TestUpdateRedisMongo(t *testing.T) {
    // 1) Connect to the Atlas cluster using the same URI as in UpdateRedisMongo
    uri := "mongodb+srv://girvarpatidar8955:eCoypzPCkQoAq3Lc@testcluster.nr48bck.mongodb.net/?retryWrites=true&w=majority&appName=TestCluster"
    ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
    defer cancel()

    client, err := mongo.Connect(ctx, options.Client().ApplyURI(uri))
    if err != nil {
        t.Fatalf("failed to connect to MongoDB Atlas: %v", err)
    }
    defer client.Disconnect(ctx)

    // 2) Seed the "mongourls" and "redisurls" collections with known data
    seedMongoURLs(t, client)
    seedRedisURLs(t, client)

    // 3) Prepare an empty config.Config
    cfg := &config.Config{}

    // 4) Call the function under test
    if err := UpdateRedisMongo(cfg); err != nil {
        t.Fatalf("UpdateRedisMongo returned error: %v", err)
    }

    // 5) Verify cfg.MongoDB was set to "mongodb://new-url" (highest version)
    if cfg.MongoDB != "mongodb://new-url" {
        t.Errorf("cfg.MongoDB = %q; want %q", cfg.MongoDB, "mongodb://new-url")
    }

    // 6) Verify cfg.RedisUrl was set to "redis://new-redis" (highest version)
    if cfg.RedisUrl != "redis://new-redis" {
        t.Errorf("cfg.RedisUrl = %q; want %q", cfg.RedisUrl, "redis://new-redis")
    }

    // 7) Since LastDbNoUsed was 10 for version 2, we expect RedisDBNo = 11
    if cfg.RedisDBNo != 11 {
        t.Errorf("cfg.RedisDBNo = %d; want %d", cfg.RedisDBNo, 11)
    }

    // 8) Finally, verify that the document in "redisurls" was updated to LastDbNoUsed = 11
    redisCol := client.Database("test").Collection("redisurls")
    var updated Redis
    filter := bson.M{"url": "redis://new-redis", "version": 2}
    if err := redisCol.FindOne(ctx, filter).Decode(&updated); err != nil {
        t.Fatalf("error fetching updated redis doc: %v", err)
    }
    if updated.LastDbNoUsed != 11 {
        t.Errorf("redisurls LastDbNoUsed = %d; want %d", updated.LastDbNoUsed, 11)
    }
}
