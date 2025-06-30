package main

import (
	"context"
	"flag"
	"log"
	"time"
	"strings"

	// "fmt"

	"project/internal/config"
	"project/internal/service"
)

func cobrowseSetup(cfg *config.Config, ctx context.Context) (error) {

	log.Println(*operation, *licenseKey, *domain, *partnerId)

	var err error
	cfg.MongoClient, err = config.NewMongoClient(ctx, cfg.MongoDBUri)
	if (err != nil) {
		return err
	}

	// Load the deployment configurations
	err = config.LoadDeploymentConfigs(cfg)
	if (err != nil) {
		return err
	}

	// Create the partner setup
	err = service.SetupPartner(cfg)
	if (err != nil) {
		return err
	}

	return nil
}

func licenseUpdate(cfg *config.Config, ctx context.Context) error {

	var err error
	cfg.MongoClient, err = config.NewMongoClient(ctx, cfg.MongoDBUri)
	if (err != nil) {
		log.Printf("Failed to connect to MongoDB: %v", err)
		return err
	}

	// Load the deployment configurations
	err = config.LoadBaseConfigs(cfg)
	if (err != nil) {
		log.Printf("Failed to load deployment configs: %v", err)
		return err
	}

	// Create the partner setup
	err = service.UpdateLicense(cfg)
	if (err != nil) {
		log.Printf("Failed to create partner: %v", err)
		return err
	}

	return nil
}


func GetStatus(cfg *config.Config, ctx context.Context) error {

	return nil
}

func GetError(cfg *config.Config, ctx context.Context) error {

	return nil
}


var (
	operation  = flag.String("operation", "", "The operation to perform. Valid values are: 'create', 'update', 'delete'.")
	licenseKey = flag.String("licenseKey", "", "The license key for the partner.")
	domain     = flag.String("domain", "", "The domain associated with the partner.")
	partnerId  = flag.String("partnerId", "", "The unique ID of the partner.")

	// dryRun              = flag.Bool("dryRun", false, "If true, will only fmt operations without performing actual Git/GitLab actions.")
)

func main() {
	// Parse command-line flags
	flag.Parse()


	var buf strings.Builder
	log.SetOutput(&buf)
	log.SetFlags(log.LstdFlags | log.Lshortfile)

	// create a new context with a timeout
	ctx, cancel := context.WithTimeout(context.Background(), 120*time.Second)
	defer cancel()

	// Create a new config instance
	cfg := config.NewConfigFromInput(*licenseKey, *domain, *partnerId)
	var err error


	if (*operation == "cobrowse-setup-for-partner") {

		err = cobrowseSetup(&cfg, ctx)

	} else if (*operation == "cobrowse-update-license-key") {

		err = licenseUpdate(&cfg, ctx)

	} else if (*operation == "cobrowse-setup-status") {

		err = GetStatus(&cfg, ctx)

	} else if (*operation == "cobrowse-delete-partner") {

		err = GetError(&cfg, ctx)

	}

	if ((*operation == "cobrowse-setup-for-partner") || (*operation == "cobrowse-update-license-key")) {
		
		if (err != nil) {

			config.WriteLogToMongoDB(&cfg, buf.String(), err.Error())

		} else {

			config.WriteLogToMongoDB(&cfg, buf.String(), "")

		}

	}

}
