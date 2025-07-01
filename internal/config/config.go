package config

import (
	"os"

	"go.mongodb.org/mongo-driver/mongo"
)

type Config struct {
	// environment variables (mongoDB details)
	MongoDBUri string
	MongoDbName string
	CobrowseMongoDbUrlCollection string
	CobrowseRedisUrlCollection string
	CobrowseConfigCollection string
	CobrowseLogsCollection string
	// jenkins job id
	JobId string

	// gitlab repo details
	GitlabBaseUrl string
	GitlabAccessToken string
	GitlabProjectID string
	GitlabBranchName string
	GitlabFilePath string
	HelmChartPath string

	// values.yaml details
	ReleaseName string
	CobrowseMongoDbUrl string
	CobrowseRedisUrl string
	CobrowseRedisDbNo int
	K8sClusterNamespace string

	// input parameters
	LicenseKey string
	Domain string
	PartnerId string

	// mongoDB client
	MongoClient *mongo.Client
}

func initMongoConnectionConfig(cfg *Config) {
	cfg.MongoDBUri = os.Getenv("cobrowse_mongo_uri")
	cfg.MongoDbName = os.Getenv("cobrowse_mongo_db_name")
	cfg.CobrowseMongoDbUrlCollection = os.Getenv("cobrowse_mongo_db_url_collection")
	cfg.CobrowseRedisUrlCollection = os.Getenv("cobrowse_redis_url_collection")
	cfg.CobrowseConfigCollection = os.Getenv("cobrowse_config_collection")
	cfg.CobrowseLogsCollection = os.Getenv("cobrowse_logs_collection")

	cfg.JobId = os.Getenv("job_id")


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

