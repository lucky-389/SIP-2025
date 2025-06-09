package service

import (
	"fmt"
	"project/config"
	"project/gitlab"
	"project/helm"
)

func Update_license(config *config.Config) error {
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
	root.Content[0].Content[2].HeadComment = "\n"
	root.Content[0].Content[22].HeadComment = "\n"
	root.Content[0].Content[28].HeadComment = "\n"
	root.Content[0].Content[30].HeadComment = "\n"
	root.Content[0].Content[32].HeadComment = "\n"
	root.Content[0].Content[34].HeadComment = "\n"
	
	// Update the repository
	err = gitlab.Update_repository(config, root)
	if err != nil {
		return fmt.Errorf("error updating repository: %w", err)
	}
	// Update the pod with the new license key
	err = helm.UpdateHelmPod(config)
	if err != nil {
		return fmt.Errorf("error updating the live pod: %w", err)
	}

	fmt.Println("License key updated successfully")
	return nil
}
