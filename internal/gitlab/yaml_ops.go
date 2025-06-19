package gitlab

import (
	"bytes"
	"context"
	"fmt"
	"log"
	"time"
	"strconv"

	cfg "project/internal/config"

	"gopkg.in/yaml.v3"
)

// encodeYAMLNode encodes a yaml.Node into a byte slice with 2-space indentation.
func encodeYAMLNode(node *yaml.Node) ([]byte, error) {
	var buf bytes.Buffer
	encoder := yaml.NewEncoder(&buf)
	encoder.SetIndent(2)
	err := encoder.Encode(node)
	if (err != nil) {
		return nil, fmt.Errorf("error encoding YAML node: %w", err)
	}
	encoder.Close()
	return buf.Bytes(), nil
}

// decodeYAMLBytes decodes a byte slice into a yaml.Node.
func decodeYAMLBytes(data []byte) (*yaml.Node, error) {
	var root yaml.Node
	err := yaml.Unmarshal(data, &root)
	if (err != nil) {
		return nil, fmt.Errorf("error unmarshalling YAML bytes: %w", err)
	}
	return &root, nil
}

// DeployValuesFile creates a branch, commits a new values.yaml, and raises a merge request.
func DeployValuesFile(cfg *cfg.Config, valuesRoot *yaml.Node) error {
	log.Println("Attempting to orchestrate deployment of values.yaml file via Merge Request...")

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	//	FOR TESTING ONLY
	cfg.GitlabFilePath += strconv.Itoa(int(time.Now().Unix()))
	// fmt.Println("filePath: ", cfg.GitlabFilePath)
	//	FOR TESTING ONLY

	targetBranch := cfg.GitlabBranchName
	exists, err := CheckFileExists(cfg, cfg.GitlabFilePath, targetBranch)
	if (err != nil) {
		return fmt.Errorf("failed to check existing values.yaml file on target branch '%s': %w", targetBranch, err)
	}
	if (exists) {
		return fmt.Errorf("values.yaml file already exists for partner %s on target branch '%s' at %s. Use update workflow instead", cfg.PartnerId, targetBranch, cfg.GitlabFilePath)
	}

	encodedContent, err := encodeYAMLNode(valuesRoot)
	if (err != nil) {
		return fmt.Errorf("error encoding YAML for deployment: %w", err)
	}
	encodedContentString := string(encodedContent)

	sourceBranch := fmt.Sprintf("cobrowse-setup-%s", cfg.ReleaseName)
	log.Printf("Calculated new source branch: %s", sourceBranch)

	commitMessage := fmt.Sprintf("feat: Add initial values.yaml for new partner %s (ID: %s)", cfg.Domain, cfg.PartnerId)
	log.Printf("Committing values.yaml to branch '%s'...", sourceBranch)
	_, err = CommitFileUpdate(ctx, cfg, CreateCommitPayload{
		Branch:        sourceBranch,
		CommitMessage: commitMessage,
		Actions: []CommitAction{
			{
				Action:   "create",
				FilePath: cfg.GitlabFilePath,
				Content:  encodedContentString,
				Encoding: "text",
			},
		},
		StartBranch: targetBranch,
	})
	if (err != nil) {
		return fmt.Errorf("failed to commit values.yaml to new branch '%s': %w", sourceBranch, err)
	}
	log.Printf("Values.yaml committed successfully to branch '%s'.", sourceBranch)

	mrTitle := fmt.Sprintf("feat: Initial Cobrowse Deployment for %s", cfg.Domain)
	mrDescription := fmt.Sprintf("This merge request adds the initial `values.yaml` configuration for the new Cobrowse partner: `%s` (Partner ID: `%s`).\n\nFile path: `%s`\n\n_Generated automatically._", cfg.Domain, cfg.PartnerId, cfg.GitlabFilePath)
	log.Printf("Raising merge request from '%s' to '%s'...", sourceBranch, targetBranch)

	mr, err := RaiseMergeRequest(cfg, sourceBranch, targetBranch, mrTitle, mrDescription)
	if (err != nil) {
		return fmt.Errorf("failed to raise merge request for new values.yaml: %w", err)
	}

	for (true) {
		mr, err = GetMergeRequest(cfg, mr.IID)
		if (err != nil) {
			return fmt.Errorf("failed to retrieve merge request: %w", err)
		}
		if (mr.MergeStatus == "can_be_merged") {
			break
		}
	}

	err = AutoMergeMR(cfg, mr.IID)
	if (err != nil) {
		return fmt.Errorf("failed to auto-merge merge request: %w", err)
	}

	log.Printf("Merge Request successfully raised and merged to deploy values.yaml for partner %s", cfg.PartnerId)

	log.Println("Orchestration for values.yaml deployment completed successfully via Merge Request.")
	return nil
}

// GetValuesFileNode retrieves the values.yaml file from GitLab and decodes it into a yaml.Node.
func GetValuesFileNode(cfg *cfg.Config) (*yaml.Node, error) {
	log.Println("Fetching values.yaml file from GitLab...")

	data, err := GetFileContent(cfg, cfg.GitlabFilePath, cfg.GitlabBranchName)
	if (err != nil) {
		return nil, fmt.Errorf("failed to get values.yaml file content: %w", err)
	}

	rootNode, err := decodeYAMLBytes(data)
	if (err != nil) {
		return nil, fmt.Errorf("failed to decode values.yaml content: %w", err)
	}

	log.Printf("Successfully fetched and parsed values.yaml from %s\n", cfg.GitlabFilePath)
	return rootNode, nil
}

// UpdateValuesFile creates a branch, commits an updated values.yaml, and raises a merge request.
func UpdateValuesFile(cfg *cfg.Config, valuesRoot *yaml.Node) error {
	log.Println("Attempting to orchestrate update of values.yaml file via Merge Request...")

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	targetBranch := cfg.GitlabBranchName

	encodedContent, err := encodeYAMLNode(valuesRoot)
	if (err != nil) {
		return fmt.Errorf("error encoding YAML for update: %w", err)
	}
	encodedContentString := string(encodedContent)

	sourceBranch := fmt.Sprintf("update-cobrowse-license-%s", cfg.ReleaseName)
	log.Printf("Calculated new source branch: %s", sourceBranch)

	commitMessage := fmt.Sprintf("fix: Update license key for partner %s (ID: %s)", cfg.Domain, cfg.PartnerId)
	log.Printf("Committing values.yaml update to branch '%s'...", sourceBranch)
	_, err = CommitFileUpdate(ctx, cfg, CreateCommitPayload{
		Branch:        sourceBranch,
		CommitMessage: commitMessage,
		Actions: []CommitAction{
			{
				Action:   "update",
				FilePath: cfg.GitlabFilePath,
				Content:  encodedContentString,
				Encoding: "text",
			},
		},
		StartBranch: targetBranch,
	})
	if (err != nil) {
		return fmt.Errorf("failed to commit updated values.yaml to branch '%s': %w", sourceBranch, err)
	}
	log.Printf("Values.yaml update committed successfully to branch '%s'.", sourceBranch)

	mrTitle := fmt.Sprintf("chore: Update Cobrowse License for %s", cfg.Domain)
	mrDescription := fmt.Sprintf("This merge request updates the `values.yaml` configuration for Cobrowse partner: `%s` (Partner ID: `%s`).\n\nSpecifically, it updates the license key.\n\nFile path: `%s`\n\n_Generated automatically._", cfg.Domain, cfg.PartnerId, cfg.GitlabFilePath)
	log.Printf("Raising merge request from '%s' to '%s'...", sourceBranch, targetBranch)

	mr, err := RaiseMergeRequest(cfg, sourceBranch, targetBranch, mrTitle, mrDescription)
	if (err != nil) {
		return fmt.Errorf("failed to raise merge request for values.yaml update: %w", err)
	}

	for (true) {
		mr, err = GetMergeRequest(cfg, mr.IID)
		if (err != nil) {
			return fmt.Errorf("failed to retrieve merge request: %w", err)
		}
		if (mr.MergeStatus == "can_be_merged") {
			break
		}
	}

	err = AutoMergeMR(cfg, mr.IID)
	if (err != nil) {
		return fmt.Errorf("failed to auto-merge merge request: %w", err)
	}
	log.Printf("merge request successfully raised and merged to update license key for partner %s", cfg.PartnerId)

	log.Println("Orchestration for values.yaml update completed successfully via Merge Request.")
	return nil
}
