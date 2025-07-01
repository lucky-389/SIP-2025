package gitlab

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"

	"project/internal/config"
)

// performGitlabRequest executes HTTP requests against the GitLab API for file endpoints.
func performGitlabRequest(ctx context.Context, cfg *config.Config, method, endpointPath string, requestBody io.Reader) (*http.Response, error) {
	fullURL := fmt.Sprintf("%s/projects/%s/repository/files/%s", cfg.GitlabBaseUrl, cfg.GitlabProjectID, endpointPath)

	req, err := http.NewRequestWithContext(ctx, method, fullURL, requestBody)
	if (err != nil) {
		return nil, fmt.Errorf("error creating GitLab request: %w", err)
	}

	req.Header.Set("Private-Token", cfg.GitlabAccessToken)
	req.Header.Set("Content-Type", "application/json")

	client := &http.Client{Timeout: 10 * time.Second}
	resp, err := client.Do(req)
	if (err != nil) {
		return nil, fmt.Errorf("error sending GitLab request to %s: %w", fullURL, err)
	}

	return resp, nil
}

// performGitlabURLRequest executes HTTP requests against the GitLab API for arbitrary URLs.
func performGitlabURLRequest(ctx context.Context, cfg *config.Config, method, url string, requestBody io.Reader) (*http.Response, error) {

	req, err := http.NewRequestWithContext(ctx, method, url, requestBody)
	if (err != nil) {
		return nil, fmt.Errorf("error creating GitLab request: %w", err)
	}

	req.Header.Set("Private-Token", cfg.GitlabAccessToken)
	req.Header.Set("Content-Type", "application/json")

	client := &http.Client{Timeout: 10 * time.Second}
	resp, err := client.Do(req)
	if (err != nil) {
		return nil, fmt.Errorf("error sending GitLab request to %s: %w", url, err)
	}

	return resp, nil
}


// CreateBranch creates a new branch in the GitLab repository.
func CreateBranch(ctx context.Context, cfg *config.Config, payload CreateBranchPayload) (*CreateBranchResponse, error) {
	apiURL := fmt.Sprintf("%s/projects/%s/repository/branches",
		cfg.GitlabBaseUrl,
		cfg.GitlabProjectID)

	requestBody, err := json.Marshal(payload)
	if (err != nil) {
		return nil, fmt.Errorf("failed to marshal create branch payload: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, "POST", apiURL, bytes.NewBuffer(requestBody))
	if (err != nil) {
		return nil, fmt.Errorf("failed to create GitLab create branch API request: %w", err)
	}

	req.Header.Set("PRIVATE-TOKEN", cfg.GitlabAccessToken)
	req.Header.Set("Content-Type", "application/json")

	client := &http.Client{Timeout: 10 * time.Second}
	resp, err := client.Do(req)
	if (err != nil) {
		return nil, fmt.Errorf("failed to execute GitLab create branch API request: %w", err)
	}
	defer resp.Body.Close()

	bodyBytes, err := io.ReadAll(resp.Body)
	if (err != nil) {
		return nil, fmt.Errorf("failed to read response body from GitLab create branch API: %w", err)
	}

	if resp.StatusCode >= 400 {
		return nil, fmt.Errorf("failed to create branch '%s' from '%s' in GitLab (Status: %s, Body: %s)",
			payload.Branch, payload.Ref, resp.Status, string(bodyBytes))
	}

	var branchResponse CreateBranchResponse
	err = json.Unmarshal(bodyBytes, &branchResponse)
	if (err != nil) {
		return nil, fmt.Errorf("failed to unmarshal GitLab create branch API response: %w", err)
	}

	return &branchResponse, nil
}

// CommitFileUpdate creates a new commit in GitLab to update a file.
func CommitUpdate(ctx context.Context, cfg *config.Config, payload CreateCommitPayload) (*CreateCommitResponse, error) {
	apiURL := fmt.Sprintf("%s/projects/%s/repository/commits", cfg.GitlabBaseUrl, cfg.GitlabProjectID)

	requestBody, err := json.Marshal(payload)
	if (err != nil) {
		return nil, fmt.Errorf("failed to marshal create commit payload: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, "POST", apiURL, bytes.NewBuffer(requestBody))
	if (err != nil) {
		return nil, fmt.Errorf("failed to create GitLab commit API request: %w", err)
	}

	req.Header.Set("PRIVATE-TOKEN", cfg.GitlabAccessToken)
	req.Header.Set("Content-Type", "application/json")

	client := &http.Client{Timeout: 10 * time.Second}
	resp, err := client.Do(req)
	if (err != nil) {
		return nil, fmt.Errorf("failed to execute GitLab commit API request: %w", err)
	}
	defer resp.Body.Close()

	bodyBytes, err := io.ReadAll(resp.Body)
	if (err != nil) {
		return nil, fmt.Errorf("failed to read response body from GitLab commit API: %w", err)
	}

	if (resp.StatusCode >= 400) {
		return nil, fmt.Errorf("failed to commit file update to branch '%s' in GitLab (Status: %s, Body: %s)", payload.Branch, resp.Status, string(bodyBytes))
	}

	var commitResponse CreateCommitResponse
	err = json.Unmarshal(bodyBytes, &commitResponse)
	if (err != nil) {
		return nil, fmt.Errorf("failed to unmarshal GitLab commit API response: %w", err)
	}

	return &commitResponse, nil
}
