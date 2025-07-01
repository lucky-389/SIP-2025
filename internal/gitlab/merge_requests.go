package gitlab

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"

	// "log"
	"net/http"
	"time"

	"project/internal/config"
)

// Pipeline represents the minimal fields we need from the GitLab pipelines API.
type Pipeline struct {
	ID     int    `json:"id"`
	Status string `json:"status"`
}

// ListMergeRequestPipelines fetches the pipelines for the given MR.
func ListMergeRequestPipelines(cfg *config.Config, mrIID int) ([]Pipeline, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 300*time.Second)
	defer cancel()

	url := fmt.Sprintf("%s/projects/%s/merge_requests/%d/pipelines",
		cfg.GitlabBaseUrl, cfg.GitlabProjectID, mrIID)

	resp, err := performGitlabURLRequest(ctx, cfg, "GET", url, nil)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("failed to list pipelines (status %s): %s", resp.Status, string(body))
	}

	var pipelines []Pipeline
	err = json.NewDecoder(resp.Body).Decode(&pipelines)
	if err != nil {
		return nil, fmt.Errorf("failed to decode pipelines: %w", err)
	}
	return pipelines, nil
}

// waitForFirstPipeline blocks until at least one pipeline appears on the MR.
func waitForFirstPipeline(cfg *config.Config, mrIID int) error {
	ticker := time.NewTicker(5 * time.Second)
	defer ticker.Stop()
	timeout := time.After(2 * time.Minute)

	for {
		select {
		case <-timeout:
			return fmt.Errorf("timeout waiting for pipeline on MR !%d", mrIID)
		case <-ticker.C:
			pls, err := ListMergeRequestPipelines(cfg, mrIID)
			if err != nil {
				return err
			}
			if len(pls) > 0 {
				return nil
			}
		}
	}
}

// waitForMerge polls GitLab until the MR’s state flips to "merged".
func waitForMerge(cfg *config.Config, mrIID int) error {
	ticker := time.NewTicker(5 * time.Second)
	defer ticker.Stop()
	timeout := time.After(10 * time.Minute)

	for {
		select {
		case <-timeout:
			return fmt.Errorf("timeout waiting for MR !%d to merge", mrIID)
		case <-ticker.C:
			// GET /projects/:id/merge_requests/:iid
			url := fmt.Sprintf("%s/projects/%s/merge_requests/%d",
				cfg.GitlabBaseUrl, cfg.GitlabProjectID, mrIID)

			resp, err := performGitlabURLRequest(context.Background(), cfg, "GET", url, nil)
			if err != nil {
				return err
			}
			defer resp.Body.Close()

			if resp.StatusCode != http.StatusOK {
				body, _ := io.ReadAll(resp.Body)
				return fmt.Errorf("error fetching MR !%d: status %s, body %q", mrIID, resp.Status, string(body))
			}

			var mr struct {
				State    string     `json:"state"`
				MergedAt *time.Time `json:"merged_at"`
			}
			if err := json.NewDecoder(resp.Body).Decode(&mr); err != nil {
				return fmt.Errorf("failed to decode MR !%d response: %w", mrIID, err)
			}

			// Either the state flips to "merged" or merged_at becomes non‐nil
			if mr.State == "merged" || mr.MergedAt != nil {
				return nil
			}
		}
	}
}

// after RaiseMergeRequest returns mrResponse…
func AutoMergeMR(cfg *config.Config, sourceBranch string, mrTitle string, mrDescription string) error {

	// Wait for at least one pipeline to appear on the MR
	mr, err := RaiseMergeRequest(cfg, sourceBranch, cfg.GitlabBranchName, mrTitle, mrDescription)
	if err != nil {
		return fmt.Errorf("failed to raise merge request: %w", err)
	}

	// Wait for GitLab to enqueue at least one pipeline on the MR branch
	err = waitForFirstPipeline(cfg, mr.IID)
	if err != nil {
		return err
	}

	for {
		mr, err = GetMergeRequest(cfg, mr.IID)
		if err != nil {
			return err
		}
		if mr.MergeStatus == "can_be_merged" {
			break
		}
	}

	ctx, cancel := context.WithTimeout(context.Background(), 300*time.Second)
	defer cancel()

	url := fmt.Sprintf("%s/projects/%s/merge_requests/%d/merge?merge_when_pipeline_succeeds=true", cfg.GitlabBaseUrl, cfg.GitlabProjectID, mr.IID)

	resp, err := performGitlabURLRequest(ctx, cfg, "PUT", url, nil)
	if err != nil {
		return fmt.Errorf("auto-merge request failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 300 {
		body, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("auto-merge failed (status %s): %s", resp.Status, string(body))
	}

	// log.Printf("Waiting for merge request to be merged...")
	err = waitForMerge(cfg, mr.IID)
	if err != nil {
		return fmt.Errorf("failed to wait for merge request to be merged: %w", err)
	}

	return nil
}

func GetMergeRequest(cfg *config.Config, mrIID int) (*CreateMergeRequestResponse, error) {

	ctx, cancel := context.WithTimeout(context.Background(), 300*time.Second)
	defer cancel()

	url := fmt.Sprintf("%s/projects/%s/merge_requests/%d", cfg.GitlabBaseUrl, cfg.GitlabProjectID, mrIID)
	req, err := http.NewRequestWithContext(ctx, "GET", url, nil)
	if err != nil {
		return nil, fmt.Errorf("creating merge request GET request: %w", err)
	}
	req.Header.Set("Private-Token", cfg.GitlabAccessToken)
	req.Header.Set("Content-Type", "application/json")
	client := &http.Client{Timeout: 10 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("getting merge request: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("failed to get merge request (status %s): %s", resp.Status, string(body))
	}
	var mrResponse CreateMergeRequestResponse
	err = json.NewDecoder(resp.Body).Decode(&mrResponse)
	if err != nil {
		return nil, fmt.Errorf("failed to decode merge request response: %w", err)
	}
	return &mrResponse, nil
}

// RaiseMergeRequest creates a new merge request in GitLab.
func RaiseMergeRequest(cfg *config.Config, sourceBranch string, targetBranch string, title string, description string) (*CreateMergeRequestResponse, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 300*time.Second)
	defer cancel()

	payload := CreateMergeRequestPayload{
		SourceBranch:       sourceBranch,
		TargetBranch:       targetBranch,
		Title:              title,
		Description:        description,
		RemoveSourceBranch: true,
		Squash:             true,
	}

	apiURL := fmt.Sprintf("%s/projects/%s/merge_requests", cfg.GitlabBaseUrl, cfg.GitlabProjectID)

	requestBody, err := json.Marshal(payload)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal merge request payload: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, "POST", apiURL, bytes.NewBuffer(requestBody))
	if err != nil {
		return nil, fmt.Errorf("error creating GitLab MR API request: %w", err)
	}

	req.Header.Set("Private-Token", cfg.GitlabAccessToken)
	req.Header.Set("Content-Type", "application/json")

	client := &http.Client{Timeout: 10 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("error sending GitLab MR API request to %s: %w", apiURL, err)
	}
	defer resp.Body.Close()

	bodyBytes, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response body from GitLab MR API: %w", err)
	}

	if resp.StatusCode >= 400 {
		return nil, fmt.Errorf("failed to create merge request in GitLab (Status: %s, Body: %s)", resp.Status, string(bodyBytes))
	}

	var mrResponse CreateMergeRequestResponse
	err = json.Unmarshal(bodyBytes, &mrResponse)
	if err != nil {
		return nil, fmt.Errorf("failed to unmarshal GitLab MR API response: %w", err)
	}

	// FOR TESTING ONLY
	// log.Printf("merge status: %s\n", mrResponse.MergeStatus)
	// FOR TESTING ONLY

	return &mrResponse, nil
}
