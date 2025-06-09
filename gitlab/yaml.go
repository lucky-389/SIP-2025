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
	encoder.SetIndent(2)
	err := encoder.Encode(&root)
	if (err != nil) {
		return fmt.Errorf("error encoding YAML: %w", err)
	}
	encoder.Close()

	updatedContent := buf.Bytes()
	var updateUrl string = fmt.Sprintf("%s/projects/%s/repository/files/%s", config.GitlabBaseUrl, string(config.ProjectID), url.PathEscape(config.FilePath))
	body := map[string]string{
		"branch": config.BranchName,
		"commit_message": "Update license key",
		"content": string(updatedContent),
	}
	jsonBody, err := json.Marshal(body)
	if (err != nil) {
		return fmt.Errorf("error marshalling JSON: %w", err)
	}

	req, err := http.NewRequest("PUT", updateUrl, bytes.NewBuffer(jsonBody))
	if (err != nil) {
		return fmt.Errorf("error creating request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Private-Token", config.AccessToken)
	client := &http.Client{}
	resp, err := client.Do(req)
	if (err != nil) {
		return fmt.Errorf("error sending request: %w", err)
	}
	defer resp.Body.Close()

	if (resp.StatusCode == http.StatusOK || resp.StatusCode == http.StatusCreated) {
		fmt.Println("License key updated successfully")
	} else {
		return fmt.Errorf("failed to update file: %s", resp.Status)
	}
	return nil
}

func ifPresent(config *config.Config) error {
	// Check if the file already exists in the repository
	var checkUrl string = fmt.Sprintf("%s/projects/%s/repository/files/%s?ref=%s", config.GitlabBaseUrl, string(config.ProjectID), url.PathEscape(config.FilePath), config.BranchName)
	req, err := http.NewRequest("GET", checkUrl, nil)
	if (err != nil) {
		return fmt.Errorf("error creating request: %w", err)
	}
	req.Header.Set("Private-Token", config.AccessToken)

	client := &http.Client{}
	resp, err := client.Do(req)
	if (err != nil) {
		return fmt.Errorf("error sending request: %w", err)
	}
	defer resp.Body.Close()

	if (resp.StatusCode == http.StatusOK) {
		return fmt.Errorf("file already exists at %s", config.FilePath)
	}
	if (resp.StatusCode != http.StatusNotFound) {
		return fmt.Errorf("failed to check file existence: %s", resp.Status)
	}
	return nil
}

func Create_repository(config *config.Config, root yaml.Node) (error) {
	// Check if the file already exists
	// fmt.Println(("Checking if the file already exists..."))
	err := ifPresent(config)
	if (err != nil) {
		return fmt.Errorf("error: %w", err)
	}
	fmt.Println("File does not exist, proceeding to create a new file...")
	var buf bytes.Buffer
	encoder := yaml.NewEncoder(&buf)
	encoder.SetIndent(2)
	err = encoder.Encode(&root)
	fmt.Println("Encoding YAML...")
	if (err != nil) {
		return fmt.Errorf("error encoding YAML: %w", err)
	}
	encoder.Close()
	fmt.Println("Encoding YAML completed successfully")
	updatedContent := buf.Bytes()
	fmt.Println("Preparing to create a new file with the following content:", string(updatedContent))
	var updateUrl string = fmt.Sprintf("%s/projects/%s/repository/files/%s", config.GitlabBaseUrl, string(config.ProjectID), url.PathEscape(config.FilePath))
	fmt.Println("updatedUrl: ",updateUrl)
	body := map[string]string{
		"branch": config.BranchName,
		"commit_message": "adding new partner",
		"content": string(updatedContent),
	}
	jsonBody, err := json.Marshal(body)
	if (err != nil) {
		return fmt.Errorf("error marshalling JSON: %w", err)
	}

	req, err := http.NewRequest("POST", updateUrl, bytes.NewBuffer(jsonBody))
	if (err != nil) {
		return fmt.Errorf("error creating request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Private-Token", config.AccessToken)
	client := &http.Client{}
	resp, err := client.Do(req)
	if (err != nil) {
		return fmt.Errorf("error sending request: %w", err)
	}
	defer resp.Body.Close()

	if (resp.StatusCode == http.StatusOK || resp.StatusCode == http.StatusCreated) {
		fmt.Println("New partner created successfully with values.yaml file at", config.FilePath)
	} else {
		return fmt.Errorf("failed to create file: %s", resp.Status)
	}
	return nil
}

func Get_yaml(config *config.Config)(root yaml.Node, err error) {
	var Url string = fmt.Sprintf("%s/projects/%s/repository/files/%s/raw?ref=%s", config.GitlabBaseUrl, config.ProjectID, url.PathEscape(config.FilePath), config.BranchName)
	
	req, err := http.NewRequest("GET", Url, nil)
	if (err != nil) {
		return root, fmt.Errorf("error creating request: %w", err)
	}
	req.Header.Set("Private-Token", config.AccessToken)
	client := &http.Client{}
	resp, err := client.Do(req)
	if (err != nil) {
		return root, fmt.Errorf("error sending request: %w", err)
	}
	defer resp.Body.Close()

	if (resp.StatusCode != http.StatusOK) {
		return root, fmt.Errorf("failed to get file: %s", resp.Status)
	}
	
	data, err := io.ReadAll(resp.Body)
	if (err != nil) {
		return root, fmt.Errorf("error reading response body: %w", err)
	}

	err = yaml.Unmarshal(data, &root)
	if (err != nil) {
		return root, fmt.Errorf("error unmarshalling YAML: %w", err)
	}
	return root, nil
}
