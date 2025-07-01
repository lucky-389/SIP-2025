package gitlab

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"time"

	"project/internal/config"
)

// GetFileContent fetches the raw content of a file from a GitLab repository.
func GetFileContent(cfg *config.Config, filePath, branch string) ([]byte, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 300*time.Second)
	defer cancel()

	endpoint := fmt.Sprintf("%s/raw?ref=%s", url.PathEscape(filePath), branch)

	resp, err := performGitlabRequest(ctx, cfg, "GET", endpoint, nil)
	if (err != nil) {
		return nil, err
	}
	defer resp.Body.Close()

	if (resp.StatusCode != http.StatusOK) {
		bodyBytes, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("failed to get file '%s' from GitLab (Status: %s, Body: %s)", filePath, resp.Status, string(bodyBytes))
	}

	data, err := io.ReadAll(resp.Body)
	if (err != nil) {
		return nil, fmt.Errorf("error reading response body from GitLab: %w", err)
	}

	return data, nil
}

// CheckFileExists returns true if a file exists in the GitLab repository.
func CheckFileExists(cfg *config.Config, filePath, branch string) (bool, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 300*time.Second)
	defer cancel()

	endpoint := fmt.Sprintf("%s/raw?ref=%s", url.PathEscape(filePath), branch)

	resp, err := performGitlabRequest(ctx, cfg, "GET", endpoint, nil)
	if (err != nil) {
		return false, err
	}
	defer resp.Body.Close()

	if (resp.StatusCode == http.StatusOK) {
		return true, nil
	}
	if (resp.StatusCode == http.StatusNotFound) {
		return false, nil
	}

	bodyBytes, _ := io.ReadAll(resp.Body)
	return false, fmt.Errorf("failed to check file existence in GitLab (Status: %s, Body: %s)", resp.Status, string(bodyBytes))
}

// CreateFile creates a new file in the GitLab repository.
func CreateFile(cfg *config.Config, filePath, branch, commitMessage string, content []byte) error {
	ctx, cancel := context.WithTimeout(context.Background(), 300*time.Second)
	defer cancel()

	body := map[string]string{
		"branch":         branch,
		"commit_message": commitMessage,
		"content":        string(content),
	}
	jsonBody, err := json.Marshal(body)
	if (err != nil) {
		return fmt.Errorf("error marshalling JSON for file creation: %w", err)
	}

	endpoint := url.PathEscape(filePath)

	resp, err := performGitlabRequest(ctx, cfg, "POST", endpoint, bytes.NewBuffer(jsonBody))
	if (err != nil) {
		return err
	}
	defer resp.Body.Close()

	if (resp.StatusCode == http.StatusOK || resp.StatusCode == http.StatusCreated) {
		return nil
	}

	bodyBytes, _ := io.ReadAll(resp.Body)
	return fmt.Errorf("failed to create file '%s' in GitLab (Status: %s, Body: %s)", filePath, resp.Status, string(bodyBytes))
}

// UpdateFile updates an existing file in the GitLab repository.
func UpdateFile(cfg *config.Config, filePath, branch, commitMessage string, content []byte) error {
	ctx, cancel := context.WithTimeout(context.Background(), 300*time.Second)
	defer cancel()

	body := map[string]string{
		"branch":         branch,
		"commit_message": commitMessage,
		"content":        string(content),
	}
	jsonBody, err := json.Marshal(body)
	if (err != nil) {
		return fmt.Errorf("error marshalling JSON for file update: %w", err)
	}

	endpoint := url.PathEscape(filePath)

	resp, err := performGitlabRequest(ctx, cfg, "PUT", endpoint, bytes.NewBuffer(jsonBody))
	if (err != nil) {
		return err
	}
	defer resp.Body.Close()

	if (resp.StatusCode == http.StatusOK) {
		return nil
	}

	bodyBytes, _ := io.ReadAll(resp.Body)
	return fmt.Errorf("failed to update file '%s' in GitLab (Status: %s, Body: %s)", filePath, resp.Status, string(bodyBytes))
}
