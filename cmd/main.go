package main

import (
	"context"
	"flag"
	"log"
	"strings"
	"time"

	"project/internal/config"
	"project/internal/service"
)

func cobrowseSetup(cfg *config.Config, ctx context.Context) error {

	var err error

	st := time.Now()

	cfg.MongoClient, err = config.NewMongoClient(ctx, cfg.MongoDBUri)
	if err != nil {
		return err
	}

	err = config.LoadDeploymentConfigs(cfg)
	if err != nil {
		return err
	}

	err = service.SetupPartner(cfg)
	if err != nil {
		return err
	}

	log.Printf("Cobrowse setup completed in %s\n", time.Since(st))

	return nil
}

func licenseUpdate(cfg *config.Config, ctx context.Context) error {

	var err error
	cfg.MongoClient, err = config.NewMongoClient(ctx, cfg.MongoDBUri)
	if err != nil {
		return err
	}

	err = config.LoadBaseConfigs(cfg)
	if err != nil {
		return err
	}

	err = service.UpdateLicense(cfg)
	if err != nil {
		return err
	}

	return nil
}

func UpdateStatusError(cfg *config.Config, ctx context.Context) error {

	var err error
	cfg.MongoClient, err = config.NewMongoClient(ctx, cfg.MongoDBUri)
	if err != nil {
		return err
	}

	err = config.UpdateDnsTriggering(cfg, ctx)
	if err != nil {
		return err
	}

	return nil
}

var (
	operation  = flag.String("operation", "", "The operation to perform. Valid values are: 'create', 'update', 'delete'.")
	licenseKey = flag.String("licenseKey", "", "The license key for the partner.")
	domain     = flag.String("domain", "", "The domain associated with the partner.")
	partnerId  = flag.String("partnerId", "", "The unique ID of the partner.")
)

func main() {
	flag.Parse()

	var buf strings.Builder
	log.SetOutput(&buf)
	log.SetFlags(0)

	ctx, cancel := context.WithTimeout(context.Background(), 600*time.Second)
	defer cancel()

	cfg := config.NewConfigFromInput(*licenseKey, *domain, *partnerId)
	var err error

	if *operation == "cobrowse-setup-for-partner" {
		err = cobrowseSetup(&cfg, ctx)

	} else if *operation == "cobrowse-update-license-key" {
		err = licenseUpdate(&cfg, ctx)

	} else if *operation == "update-status-error" {
		err = UpdateStatusError(&cfg, ctx)
	}

	if (*operation == "cobrowse-setup-for-partner") || (*operation == "cobrowse-update-license-key") {
		if err != nil {
			config.WriteLogToMongoDB(&cfg, buf.String(), err.Error())

		} else {
			config.WriteLogToMongoDB(&cfg, buf.String(), "")
		}
	} else if *operation == "update-status-error" {

	} else {
		config.WriteLogToMongoDB(&cfg, buf.String(), "Invalid operation specified. Valid operations are: 'cobrowse-setup-for-partner', 'cobrowse-update-license-key'.")
		return
	}

	cfg.MongoClient.Disconnect(ctx)

}
