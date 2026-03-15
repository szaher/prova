package service

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"

	"github.com/szaher/designs/aiexphub/backend/internal/domain"
)

// SlackSender sends notifications to Slack
type SlackSender struct {
	botToken       string
	defaultChannel string
	enabled        bool
	httpClient     *http.Client
}

// NewSlackSender creates a new SlackSender
func NewSlackSender(botToken, defaultChannel string, enabled bool) *SlackSender {
	return &SlackSender{
		botToken:       botToken,
		defaultChannel: defaultChannel,
		enabled:        enabled,
		httpClient:     &http.Client{},
	}
}

// slackMessage represents a Slack message payload using Block Kit
type slackMessage struct {
	Channel string        `json:"channel"`
	Blocks  []slackBlock  `json:"blocks"`
	Text    string        `json:"text"` // Fallback text
}

type slackBlock struct {
	Type string          `json:"type"`
	Text *slackBlockText `json:"text,omitempty"`
}

type slackBlockText struct {
	Type string `json:"type"`
	Text string `json:"text"`
}

// Send sends a notification to Slack
func (s *SlackSender) Send(ctx context.Context, channel string, event domain.NotificationEvent) error {
	if !s.enabled {
		return nil
	}

	// Use default channel if none specified
	if channel == "" {
		channel = s.defaultChannel
	}

	// Format the message
	messageText := fmt.Sprintf("*%s*\n%s\nExperiment: %s\nActor: %s\n<%s|View Experiment>",
		event.EventType,
		event.Summary,
		event.ExperimentTitle,
		event.ActorName,
		event.Link,
	)

	message := slackMessage{
		Channel: channel,
		Text:    event.Summary, // Fallback text for notifications
		Blocks: []slackBlock{
			{
				Type: "section",
				Text: &slackBlockText{
					Type: "mrkdwn",
					Text: messageText,
				},
			},
		},
	}

	payload, err := json.Marshal(message)
	if err != nil {
		return fmt.Errorf("marshal slack message: %w", err)
	}

	// Send to Slack API
	req, err := http.NewRequestWithContext(ctx, "POST", "https://slack.com/api/chat.postMessage", bytes.NewReader(payload))
	if err != nil {
		return fmt.Errorf("create slack request: %w", err)
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+s.botToken)

	resp, err := s.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("send slack request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("slack API error: status %d", resp.StatusCode)
	}

	// Parse response to check for errors
	var slackResp struct {
		OK    bool   `json:"ok"`
		Error string `json:"error,omitempty"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&slackResp); err != nil {
		return fmt.Errorf("decode slack response: %w", err)
	}

	if !slackResp.OK {
		return fmt.Errorf("slack API error: %s", slackResp.Error)
	}

	return nil
}
