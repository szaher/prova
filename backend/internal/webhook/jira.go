package webhook

import (
	"encoding/json"
	"fmt"
)

// JiraPayload represents a parsed Jira webhook event.
type JiraPayload struct {
	WebhookEvent string `json:"webhookEvent"`
	Issue        struct {
		Key    string `json:"key"`
		Fields struct {
			Project struct {
				Key string `json:"key"`
			} `json:"project"`
			Status struct {
				Name string `json:"name"`
			} `json:"status"`
			Summary string `json:"summary"`
		} `json:"fields"`
	} `json:"issue"`
	Changelog *struct {
		Items []struct {
			Field      string `json:"field"`
			FromString string `json:"fromString"`
			ToString   string `json:"toString"`
		} `json:"items"`
	} `json:"changelog"`
}

// ParseJiraPayload parses a raw Jira webhook payload.
func ParseJiraPayload(body []byte) (*JiraPayload, error) {
	var payload JiraPayload
	if err := json.Unmarshal(body, &payload); err != nil {
		return nil, fmt.Errorf("parse jira payload: %w", err)
	}
	return &payload, nil
}

// SourceIdentifier returns the project key used for mapping lookup.
func (p *JiraPayload) SourceIdentifier() string {
	return p.Issue.Fields.Project.Key
}

// EventType returns a normalized event type string for field mapping.
func (p *JiraPayload) EventType() string {
	switch p.WebhookEvent {
	case "jira:issue_updated":
		if p.Changelog != nil {
			for _, item := range p.Changelog.Items {
				if item.Field == "status" {
					return fmt.Sprintf("on_status_%s", item.ToString)
				}
			}
		}
		return "on_issue_updated"
	case "jira:issue_created":
		return "on_issue_created"
	case "jira:issue_deleted":
		return "on_issue_deleted"
	default:
		return p.WebhookEvent
	}
}
