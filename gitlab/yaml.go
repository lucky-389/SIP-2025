package gitlab

import (
	"fmt"
	"bytes"
	"io"
	"project/config"
	"gopkg.in/yaml.v3"
	"net/http"
	"encoding/json"
	"net/url"
)

func Update_repository(config *config.Config, root yaml.Node) error {
	var buf bytes.Buffer
	encoder := yaml.NewEncoder(&buf)
	encoder.SetIndent(2) // Set indentation for better readability
	err := encoder.Encode(&root)
	if err != nil {
		return fmt.Errorf("error encoding YAML: %w", err)
	}
	encoder.Close()
	updatedContent := buf.Bytes()
	var updateUrl string = fmt.Sprintf("https://gitlab.com/api/v4/projects/%s/repository/files/%s", string(config.ProjectID), url.PathEscape(config.FilePath))
	body := map[string]string{
		"branch": config.BranchName,
		"commit_message": "Update license key",
		"content": string(updatedContent),
	}
	jsonBody, err := json.Marshal(body)
	if err != nil {
		return fmt.Errorf("error marshalling JSON: %w", err)
	}
	req, err := http.NewRequest("PUT", updateUrl, bytes.NewBuffer(jsonBody))
	if err != nil {
		return fmt.Errorf("error creating request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Private-Token", config.AccessToken)
	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return fmt.Errorf("error sending request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusOK || resp.StatusCode == http.StatusCreated {
		fmt.Println("License key updated successfully")
	} else {
		return fmt.Errorf("failed to update file: %s", resp.Status)
	}
	return nil
}

func ifPresent(config *config.Config) error {
	// Check if the file already exists in the repository
	var checkUrl string = fmt.Sprintf("https://gitlab.com/api/v4/projects/%s/repository/files/%s?ref=%s", string(config.ProjectID), url.PathEscape(config.FilePath), config.BranchName)
	req, err := http.NewRequest("GET", checkUrl, nil)
	if err != nil {
		return fmt.Errorf("error creating request: %w", err)
	}
	req.Header.Set("Private-Token", config.AccessToken)

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return fmt.Errorf("error sending request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusOK {
		return fmt.Errorf("file already exists at %s", config.FilePath)
	}
	if resp.StatusCode != http.StatusNotFound {
		return fmt.Errorf("failed to check file existence: %s", resp.Status)
	}
	return nil
}

func Create_repository(config *config.Config, root yaml.Node) error {
	// Check if the file already exists
	err := ifPresent(config)
	fmt.Println(err)
	if err != nil {
		return fmt.Errorf("error checking file existence: %w", err)
	}

	var buf bytes.Buffer
	encoder := yaml.NewEncoder(&buf)
	encoder.SetIndent(2) // Set indentation for better readability
	err = encoder.Encode(&root)
	if err != nil {
		return fmt.Errorf("error encoding YAML: %w", err)
	}
	encoder.Close()
	updatedContent := buf.Bytes()
	var updateUrl string = fmt.Sprintf("https://gitlab.com/api/v4/projects/%s/repository/files/%s", string(config.ProjectID), url.PathEscape(config.FilePath))
	body := map[string]string{
		"branch": config.BranchName,
		"commit_message": "create new file",
		"content": string(updatedContent),
	}
	jsonBody, err := json.Marshal(body)
	if err != nil {
		return fmt.Errorf("error marshalling JSON: %w", err)
	}
	req, err := http.NewRequest("POST", updateUrl, bytes.NewBuffer(jsonBody))
	if err != nil {
		return fmt.Errorf("error creating request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Private-Token", config.AccessToken)
	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return fmt.Errorf("error sending request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusOK || resp.StatusCode == http.StatusCreated {
		fmt.Println("New partner created successfully with values.yaml file at", config.FilePath)
	} else {
		return fmt.Errorf("failed to create file: %s", resp.Status)
	}
	return nil
}

func Get_yaml(config *config.Config)(root yaml.Node, err error) {
	var Url string = fmt.Sprintf("https://gitlab.com/api/v4/projects/%s/repository/files/%s/raw?ref=%s", config.ProjectID, url.PathEscape(config.FilePath), config.BranchName)
	req, err := http.NewRequest("GET", Url, nil)
	if err != nil {
		return root, fmt.Errorf("error creating request: %w", err)
	}
	req.Header.Set("Private-Token", config.AccessToken)

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return root, fmt.Errorf("error sending request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return root, fmt.Errorf("failed to get file: %s", resp.Status)
	}
	
	data, err := io.ReadAll(resp.Body)
	if err != nil {
		return root, fmt.Errorf("error reading response body: %w", err)
	}
	// Unmarshal the YAML content
	err = yaml.Unmarshal(data, &root)
	if err != nil {
		return root, fmt.Errorf("error unmarshalling YAML: %w", err)
	}
	return root, nil
}
