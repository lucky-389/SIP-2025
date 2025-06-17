package service

import (
	"context"
	"fmt"
	"log"
	"time"

	"project/internal/config"
	"project/internal/gitlab"
	"project/internal/helm"
	"gopkg.in/yaml.v3"
)

func updateValuesNode(cfg *config.Config, root *yaml.Node) (*yaml.Node) {

	// Here i know the indexes of the nodes, but you can also iterate through the nodes to find the one you want to update
	root.Content[0].Content[7].Value = cfg.LicenseKey // Update the license key
	root.Content[0].Content[2].HeadComment = "\n"
	root.Content[0].Content[22].HeadComment = "\n"
	root.Content[0].Content[28].HeadComment = "\n"
	root.Content[0].Content[30].HeadComment = "\n"
	root.Content[0].Content[32].HeadComment = "\n"
	root.Content[0].Content[34].HeadComment = "\n"

	// for loop to update the license key
	// for i := 0; i < len(root.Content[0].Content); i++ {
	// 	if root.Content[0].Content[i].Value == "licenseKey" {
	// 		root.Content[0].Content[i+1].Value = cfg.LicenseKey // Update the license key
	// 		break
	// 	}
	// }

	return root
}

func UpdateLicense(cfg *config.Config) error {
	log.Println("Updating license key...")

	// validate the input values
	err := validateDomain(cfg)
	if (err != nil) {
		return fmt.Errorf("error validating input: %w", err)
	}
	// setup the path to the values.yaml file
	err = setFilePath(cfg)
	if (err != nil) {
		return fmt.Errorf("error setting file path: %w", err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second) // Specific context for this operation
	defer cancel()

	// Get the Yaml file from Gitlab
	root, err := gitlab.GetValuesFileNode(cfg)
	if (err != nil) {
		return fmt.Errorf("error getting YAML file: %w", err)
	}

	// Domain check	with existing values.yaml file
	if (("https://" + cfg.Domain) != root.Content[0].Content[3].Value) {
		return fmt.Errorf("provided domain does not match the one in the values.yaml file")
	}

	// Update the license key in the YAML node
	root = updateValuesNode(cfg, root)
	
	// Update the repository
	err = gitlab.UpdateValuesFile(cfg, root)
	if (err != nil) {
		return fmt.Errorf("error updating the license key: %w", err)
	}

	// Update the pod with the new license key
	_, err = helm.UpdateRelease(ctx, cfg)
	if (err != nil) {
		return fmt.Errorf("error updating the live pod: %w", err)
	}

	log.Println("License key updated successfully")

	return nil
}
