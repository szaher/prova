package domain

import (
	"encoding/json"
	"time"

	"github.com/google/uuid"
)

// HistoryEntryType represents the type of history entry
type HistoryEntryType string

const (
	HistoryEntryTypeStatusChange     HistoryEntryType = "status_change"
	HistoryEntryTypeOwnerChange      HistoryEntryType = "owner_change"
	HistoryEntryTypeDecision         HistoryEntryType = "decision"
	HistoryEntryTypeMetricUpdate     HistoryEntryType = "metric_update"
	HistoryEntryTypeSpendAdded       HistoryEntryType = "spend_added"
	HistoryEntryTypeArtifactAdded    HistoryEntryType = "artifact_added"
	HistoryEntryTypeWebhookUpdate    HistoryEntryType = "webhook_update"
	HistoryEntryTypeReopen           HistoryEntryType = "reopen"
	HistoryEntryTypeComment          HistoryEntryType = "comment"
	HistoryEntryTypeCommentReply     HistoryEntryType = "comment_reply"
	HistoryEntryTypeMVPItemAdded     HistoryEntryType = "mvp_item_added"
	HistoryEntryTypeMVPItemCompleted HistoryEntryType = "mvp_item_completed"
)

// String returns the string representation of HistoryEntryType
func (h HistoryEntryType) String() string {
	return string(h)
}

// IsValid checks if the HistoryEntryType is valid
func (h HistoryEntryType) IsValid() bool {
	switch h {
	case HistoryEntryTypeStatusChange, HistoryEntryTypeOwnerChange, HistoryEntryTypeDecision,
		HistoryEntryTypeMetricUpdate, HistoryEntryTypeSpendAdded, HistoryEntryTypeArtifactAdded,
		HistoryEntryTypeWebhookUpdate, HistoryEntryTypeReopen, HistoryEntryTypeComment,
		HistoryEntryTypeCommentReply, HistoryEntryTypeMVPItemAdded, HistoryEntryTypeMVPItemCompleted:
		return true
	default:
		return false
	}
}

// HistoryEntry represents an entry in the experiment history
type HistoryEntry struct {
	ID            uuid.UUID        `json:"id"`
	ExperimentID  uuid.UUID        `json:"experiment_id"`
	EntryType     HistoryEntryType `json:"entry_type"`
	PreviousValue json.RawMessage  `json:"previous_value,omitempty"`
	NewValue      json.RawMessage  `json:"new_value"`
	ChangedBy     string           `json:"changed_by"`
	Rationale     *string          `json:"rationale,omitempty"`
	CreatedAt     time.Time        `json:"created_at"`
}
