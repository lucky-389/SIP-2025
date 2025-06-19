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

// CreateMergeRequestPayload defines the structure for the request body when creating a new GitLab Merge Request.
type CreateMergeRequestPayload struct {
	SourceBranch       string `json:"source_branch"`
	TargetBranch       string `json:"target_branch"`
	Title              string `json:"title"`
	Description        string `json:"description,omitempty"`
	AssigneeID         int    `json:"assignee_id,omitempty"`
	ReviewerIDs        []int  `json:"reviewer_ids,omitempty"`
	Labels             string `json:"labels,omitempty"`
	RemoveSourceBranch bool   `json:"remove_source_branch,omitempty"`
	Squash             bool   `json:"squash,omitempty"`
	// Automerge          bool   `json:"merge_when_pipeline_succeeds,omitempty"`
	// AutoMergeStrategy string `json:"auto_merge_strategy,omitempty"`
	// ApprovalsBeforeMerge int   `json:"approvals_before_merge,omitempty"`
}

// CreateMergeRequestResponse defines the structure of the successful response from GitLab.
type CreateMergeRequestResponse struct {
	ID        int    `json:"id"`
	IID       int    `json:"iid"`
	ProjectID int    `json:"project_id"`
	Title     string `json:"title"`
	WebURL    string `json:"web_url"`
	State     string `json:"state"`
	MergeStatus string `json:"merge_status"`
}

// after RaiseMergeRequest returns mrResponse…
func AutoMergeMR(cfg *config.Config, mrIID int) (error) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	url := fmt.Sprintf("%s/projects/%s/merge_requests/%d/merge?merge_when_pipeline_succeeds=true", cfg.GitlabBaseUrl, cfg.GitlabProjectID, mrIID)

	req, err := http.NewRequestWithContext(ctx, "PUT", url, nil)
	if (err != nil) {
		return fmt.Errorf("creating auto-merge request: %w", err)
	}
	req.Header.Set("Private-Token", cfg.GitlabAccessToken)
	req.Header.Set("Content-Type", "application/json")

	client := &http.Client{Timeout: 10 * time.Second}
	resp, err := client.Do(req)
	if (err != nil) {
		return fmt.Errorf("auto-merge request failed: %w", err)
	}
	defer resp.Body.Close()

	if (resp.StatusCode >= 300) {
		body, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("auto-merge failed (status %s): %s", resp.Status, string(body))
	}
	return nil
}

func GetMergeRequest(cfg *config.Config, mrIID int) (*CreateMergeRequestResponse, error) {

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	url := fmt.Sprintf("%s/projects/%s/merge_requests/%d", cfg.GitlabBaseUrl, cfg.GitlabProjectID, mrIID)
	req, err := http.NewRequestWithContext(ctx, "GET", url, nil)
	if (err != nil) {
		return nil, fmt.Errorf("creating merge request GET request: %w", err)
	}
	req.Header.Set("Private-Token", cfg.GitlabAccessToken)
	req.Header.Set("Content-Type", "application/json")
	client := &http.Client{Timeout: 10 * time.Second}
	resp, err := client.Do(req)
	if (err != nil) {
		return nil, fmt.Errorf("getting merge request: %w", err)
	}
	defer resp.Body.Close()
	if (resp.StatusCode != http.StatusOK) {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("failed to get merge request (status %s): %s", resp.Status, string(body))
	}
	var mrResponse CreateMergeRequestResponse
	err = json.NewDecoder(resp.Body).Decode(&mrResponse)
	if (err != nil) {
		return nil, fmt.Errorf("failed to decode merge request response: %w", err)
	}
	return &mrResponse, nil
}

// RaiseMergeRequest creates a new merge request in GitLab.
func RaiseMergeRequest(cfg *config.Config, sourceBranch string, targetBranch string, title string, description string) (*CreateMergeRequestResponse, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	payload := CreateMergeRequestPayload{
		SourceBranch:       sourceBranch,
		TargetBranch:       targetBranch,
		Title:              title,
		Description:        description,
		RemoveSourceBranch: true,
		Squash:             true,
		// Automerge:          true, // This field is not correct for GitLab API
		// AutoMergeStrategy: "merge_when_pipeline_succeeds", // This is the correct field for GitLab
		// ApprovalsBeforeMerge: 0, // Set to 1 to require at least one approval
	}

	// fmt.Println("Automerge: ", payload.Automerge) // Not needed

	apiURL := fmt.Sprintf("%s/projects/%s/merge_requests", cfg.GitlabBaseUrl, cfg.GitlabProjectID)

	requestBody, err := json.Marshal(payload)
	if (err != nil) {
		return nil, fmt.Errorf("failed to marshal merge request payload: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, "POST", apiURL, bytes.NewBuffer(requestBody))
	if (err != nil) {
		return nil, fmt.Errorf("error creating GitLab MR API request: %w", err)
	}

	req.Header.Set("Private-Token", cfg.GitlabAccessToken)
	req.Header.Set("Content-Type", "application/json")

	client := &http.Client{Timeout: 10 * time.Second}
	resp, err := client.Do(req)
	if (err != nil) {
		return nil, fmt.Errorf("error sending GitLab MR API request to %s: %w", apiURL, err)
	}
	defer resp.Body.Close()

	bodyBytes, err := io.ReadAll(resp.Body)
	if (err != nil) {
		return nil, fmt.Errorf("failed to read response body from GitLab MR API: %w", err)
	}

	if resp.StatusCode >= 400 {
		return nil, fmt.Errorf("failed to create merge request in GitLab (Status: %s, Body: %s)", resp.Status, string(bodyBytes))
	}

	var mrResponse CreateMergeRequestResponse
	err = json.Unmarshal(bodyBytes, &mrResponse); 
	if (err != nil) {
		return nil, fmt.Errorf("failed to unmarshal GitLab MR API response: %w", err)
	}

	// FOR TESTING ONLY
	fmt.Printf("merge status: %s\n", mrResponse.MergeStatus)
	// FOR TESTING ONLY

	return &mrResponse, nil
}

// GetFileContent fetches the raw content of a file from a GitLab repository.
func GetFileContent(cfg *config.Config, filePath, branch string) ([]byte, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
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
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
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
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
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
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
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

// CreateBranchPayload defines the structure for creating a new branch.
type CreateBranchPayload struct {
	Branch string `json:"branch"`
	Ref    string `json:"ref"`
}

// CreateBranchResponse defines the simplified response from GitLab for branch creation.
type CreateBranchResponse struct {
	Name   string `json:"name"`
	Commit struct {
		ID string `json:"id"`
	} `json:"commit"`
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

	if (resp.StatusCode >= 400) {
		return nil, fmt.Errorf("failed to create branch '%s' from '%s' in GitLab (Status: %s, Body: %s)",
			payload.Branch, payload.Ref, resp.Status, string(bodyBytes))
	}

	var branchResponse CreateBranchResponse
	err = json.Unmarshal(bodyBytes, &branchResponse)
	if  (err != nil) {
		return nil, fmt.Errorf("failed to unmarshal GitLab create branch API response: %w", err)
	}

	return &branchResponse, nil
}

// CommitAction defines a single file action for a commit.
type CommitAction struct {
	Action   string `json:"action"`
	FilePath string `json:"file_path"`
	Content  string `json:"content"`
	Encoding string `json:"encoding,omitempty"`
}

// CreateCommitPayload defines the structure for creating a new commit.
type CreateCommitPayload struct {
	Branch        string         `json:"branch"`
	CommitMessage string         `json:"commit_message"`
	Actions       []CommitAction `json:"actions"`
	StartBranch   string         `json:"start_branch,omitempty"`
}

// CreateCommitResponse defines the simplified response from GitLab for a commit.
type CreateCommitResponse struct {
	ID            string `json:"id"`
	ShortID       string `json:"short_id"`
	Title         string `json:"title"`
	Message       string `json:"message"`
	WebURL        string `json:"web_url"`
	CommittedDate string `json:"committed_date"`
}

// CommitFileUpdate creates a new commit in GitLab to update a file.
func CommitFileUpdate(ctx context.Context, cfg *config.Config, payload CreateCommitPayload) (*CreateCommitResponse, error) {
	apiURL := fmt.Sprintf("%s/projects/%s/repository/commits",
		cfg.GitlabBaseUrl,
		cfg.GitlabProjectID)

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
		return nil, fmt.Errorf("failed to commit file update to branch '%s' in GitLab (Status: %s, Body: %s)",
			payload.Branch, resp.Status, string(bodyBytes))
	}

	var commitResponse CreateCommitResponse
	err = json.Unmarshal(bodyBytes, &commitResponse)
	if (err != nil) {
		return nil, fmt.Errorf("failed to unmarshal GitLab commit API response: %w", err)
	}

	return &commitResponse, nil
}
