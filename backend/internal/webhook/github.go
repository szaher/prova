package webhook

import (
	"encoding/json"
	"fmt"
)

// GitHubPayload represents a parsed GitHub webhook event.
type GitHubPayload struct {
	Action     string `json:"action"`
	Repository struct {
		FullName string `json:"full_name"`
	} `json:"repository"`
	PullRequest *struct {
		Number int    `json:"number"`
		State  string `json:"state"`
		Merged bool   `json:"merged"`
		Title  string `json:"title"`
	} `json:"pull_request"`
	Issue *struct {
		Number int    `json:"number"`
		State  string `json:"state"`
		Title  string `json:"title"`
	} `json:"issue"`
}

// ParseGitHubPayload parses a raw GitHub webhook payload.
func ParseGitHubPayload(body []byte) (*GitHubPayload, error) {
	var payload GitHubPayload
	if err := json.Unmarshal(body, &payload); err != nil {
		return nil, fmt.Errorf("parse github payload: %w", err)
	}
	return &payload, nil
}

// SourceIdentifier returns the repository full name used for mapping lookup.
func (p *GitHubPayload) SourceIdentifier() string {
	return p.Repository.FullName
}

// EventType returns a normalized event type string for field mapping.
func (p *GitHubPayload) EventType() string {
	if p.PullRequest != nil {
		if p.PullRequest.Merged {
			return "on_pr_merged"
		}
		return fmt.Sprintf("on_pr_%s", p.Action)
	}
	if p.Issue != nil {
		return fmt.Sprintf("on_issue_%s", p.Action)
	}
	return p.Action
}
