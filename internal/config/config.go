package config

import (
	// "fmt"
	"os"
	// "log"

	"go.mongodb.org/mongo-driver/mongo"
)

type Config struct {
	GitlabAccessToken string
	GitlabProjectID string
	GitlabBranchName string
	GitlabFilePath string
	ReleaseName string
	HelmChartPath string
	CobrowseMongoDbUrl string
	CobrowseRedisUrl string
	CobrowseRedisDbNo int
	GitlabBaseUrl string
	K8sClusterNamespace string

	LicenseKey string
	Domain string
	PartnerId string

	MongoClient *mongo.Client

	MongoDBUri string
	MongoDbName string
	CobrowseMongoDbUrlCollection string
	CobrowseRedisUrlCollection string
	CobrowseConfigCollection string
	CobrowseLogsCollection string

	JobId string
}

func initMongoConnectionConfig(cfg *Config) {
	cfg.MongoDBUri = os.Getenv("cobrowse_mongo_uri")
	cfg.MongoDbName = os.Getenv("cobrowse_mongo_db_name")
	cfg.CobrowseMongoDbUrlCollection = os.Getenv("cobrowse_mongo_db_url_collection")
	cfg.CobrowseRedisUrlCollection = os.Getenv("cobrowse_redis_url_collection")
	cfg.CobrowseConfigCollection = os.Getenv("cobrowse_config_collection")
	cfg.CobrowseLogsCollection = os.Getenv("cobrowse_logs_collection")

	cfg.JobId = os.Getenv("job_id")

	// FOR TESTING ONLY
	// log.Println("MongoDB URI:", cfg.MongoDBUri)
	// FOR TESTING ONLY
}

// creates and initializes a new Config struct with provided basic input parameters
func NewConfigFromInput(licenseKey string, domain string, partnerId string) (Config) {
	cfg := Config{
		LicenseKey: licenseKey,
		Domain:     domain,
		PartnerId:  partnerId,
	}

	initMongoConnectionConfig(&cfg)

	return cfg
}

