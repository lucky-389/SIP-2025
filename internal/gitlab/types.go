package gitlab

// Defines the structure for the request body when creating a new GitLab Merge Request.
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
}

// Defines the structure of the successful response from GitLab.
type CreateMergeRequestResponse struct {
	ID          int    `json:"id"`
	IID         int    `json:"iid"`
	ProjectID   int    `json:"project_id"`
	Title       string `json:"title"`
	WebURL      string `json:"web_url"`
	State       string `json:"state"`
	MergeStatus string `json:"merge_status"`
}

// Defines the structure for creating a new branch.
type CreateBranchPayload struct {
	Branch string `json:"branch"`
	Ref    string `json:"ref"`
}

// Defines the simplified response from GitLab for branch creation.
type CreateBranchResponse struct {
	Name   string `json:"name"`
	Commit struct {
		ID string `json:"id"`
	} `json:"commit"`
}

// defines a single file action for a commit.
type CommitAction struct {
	Action   string `json:"action"`
	FilePath string `json:"file_path"`
	Content  string `json:"content"`
	Encoding string `json:"encoding,omitempty"`
}

// defines the structure for creating a new commit.
type CreateCommitPayload struct {
	Branch        string         `json:"branch"`
	CommitMessage string         `json:"commit_message"`
	Actions       []CommitAction `json:"actions"`
	StartBranch   string         `json:"start_branch,omitempty"`
}

// defines the simplified response from GitLab for a commit.
type CreateCommitResponse struct {
	ID            string `json:"id"`
	ShortID       string `json:"short_id"`
	Title         string `json:"title"`
	Message       string `json:"message"`
	WebURL        string `json:"web_url"`
	CommittedDate string `json:"committed_date"`
}
