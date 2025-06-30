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

func cobrowseSetup() error {

	var buf strings.Builder
	log.SetOutput(&buf)
	log.SetFlags(log.LstdFlags | log.Lshortfile)

	// create a new context with a timeout
	ctx, cancel := context.WithTimeout(context.Background(), 120*time.Second)
	defer cancel()

	// Create a new config instance
	cfg := config.NewConfigFromInput(*licenseKey, *domain, *partnerId)

	log.Println(*operation, *licenseKey, *domain, *partnerId)

	var err error
	cfg.MongoClient, err = config.NewMongoClient(ctx, cfg.MongoDBUri)
	if err != nil {
		log.Printf("Failed to connect to MongoDB: %v", err)
		return err
	}

	// Load the deployment configurations
	err = config.LoadDeploymentConfigs(&cfg)
	if err != nil {
		log.Printf("Failed to load deployment configs: %v", err)
		return err
	}

	// Create the partner setup
	err = service.SetupPartner(&cfg)
	if err != nil {
		log.Printf("Failed to create partner: %v", err)
		return err
	}

	config.WriteLogToMongoDB(&cfg, buf.String())

	cfg.MongoClient.Disconnect(ctx)

	return nil
}

func licenseUpdate() error {

	// create a new context with a timeout
	ctx, cancel := context.WithTimeout(context.Background(), 120*time.Second)
	defer cancel()

	// Create a new config instance
	cfg := config.NewConfigFromInput(*licenseKey, *domain, *partnerId)

	var err error
	cfg.MongoClient, err = config.NewMongoClient(ctx, cfg.MongoDBUri)
	if err != nil {
		log.Printf("Failed to connect to MongoDB: %v", err)
		return err
	}

	// Load the deployment configurations
	err = config.LoadBaseConfigs(&cfg)
	if err != nil {
		log.Printf("Failed to load deployment configs: %v", err)
		return err
	}

	// Create the partner setup
	err = service.UpdateLicense(&cfg)
	if err != nil {
		log.Printf("Failed to create partner: %v", err)
		return err
	}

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

	if *operation == "cobrowse-setup-for-partner" {

		err := cobrowseSetup()
		if err != nil {
			log.Println(err)
			return
		}

	} else if *operation == "cobrowse-update-license-key" {

		err := licenseUpdate()
		if err != nil {
			log.Println(err)
			return
		}

	} else {

		log.Println("Error: Invalid operation. Valid operations are: 'cobrowse-setup-for-partner', 'cobrowse-update-license-key'.")
		return

	}

	// // writing logs to mongoDB
	// config.WriteLogToMongoDB(&config.Config{

}
