package service

import (
	"fmt"
	"project/config"
	"project/gitlab"
)

func Update_license(config *config.Config) error {
	// Update the license key in the values.yaml file
	fmt.Println("Updating license key...")
	root, err := gitlab.Get_yaml(config)
	if err != nil {
		return fmt.Errorf("error getting YAML file: %w", err)
	}
	// Domain check
	if (("https://" + config.Domain) != root.Content[0].Content[3].Value) {
		return fmt.Errorf("provided domain does not match the one in the values.yaml file")
	}
	// Here i know the indexes of the nodes, but you can also iterate through the nodes to find the one you want to update
	root.Content[0].Content[7].Value = config.LicenseKey // Update the license key
	root.Content[0].Content[2].HeadComment = "\n" // Add a comment before the license key
	root.Content[0].Content[22].HeadComment = "\n" // Add a comment before the replicas
	root.Content[0].Content[28].HeadComment = "\n" // Add a comment before the ingressHosts
	root.Content[0].Content[30].HeadComment = "\n" // Add a comment before the debug
	root.Content[0].Content[32].HeadComment = "\n" // Add a comment before the resources
	root.Content[0].Content[34].HeadComment = "\n" // Add a comment before the k8sClusterName
	
	// Update the repository with the new content
	err = gitlab.Update_repository(config, root)
	if err != nil {
		return fmt.Errorf("error updating repository: %w", err)
	}
	fmt.Println("License key updated successfully")
	return nil
}
