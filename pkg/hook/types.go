// Package hook provides types and parsing for Claude Code hook events
package hook

import (
	"encoding/json"
	"io"
	"os"
	"path/filepath"
)

// Event represents the base structure of all Claude Code hook events
type Event struct {
	// Common fields present in all hook events
	SessionID      string `json:"session_id"`
	TranscriptPath string `json:"transcript_path"`
	Cwd            string `json:"cwd"`
	PermissionMode string `json:"permission_mode"`
	HookEventName  string `json:"hook_event_name"`

	// Notification-specific fields
	Message          string `json:"message,omitempty"`
	NotificationType string `json:"notification_type,omitempty"`
	Title            string `json:"title,omitempty"`

	// Tool-related fields (PreToolUse, PostToolUse)
	ToolName     string                 `json:"tool_name,omitempty"`
	ToolInput    map[string]interface{} `json:"tool_input,omitempty"`
	ToolUseID    string                 `json:"tool_use_id,omitempty"`
	ToolResponse map[string]interface{} `json:"tool_response,omitempty"`

	// Error fields (PostToolUseFailure)
	Error       string `json:"error,omitempty"`
	IsInterrupt bool   `json:"is_interrupt,omitempty"`

	// Session fields
	Source string `json:"source,omitempty"` // For SessionStart: startup, resume, clear, compact
	Reason string `json:"reason,omitempty"` // For SessionEnd

	// UserPromptSubmit
	Prompt string `json:"prompt,omitempty"`

	// Subagent fields
	AgentID   string `json:"agent_id,omitempty"`
	AgentType string `json:"agent_type,omitempty"`
}

// NotificationType constants
const (
	NotificationPermissionPrompt = "permission_prompt"
	NotificationIdlePrompt       = "idle_prompt"
	NotificationAuthSuccess      = "auth_success"
	NotificationElicitation      = "elicitation_dialog"
)

// HookEventName constants
const (
	EventSessionStart       = "SessionStart"
	EventUserPromptSubmit   = "UserPromptSubmit"
	EventPreToolUse         = "PreToolUse"
	EventPermissionRequest  = "PermissionRequest"
	EventPostToolUse        = "PostToolUse"
	EventPostToolUseFailure = "PostToolUseFailure"
	EventNotification       = "Notification"
	EventStop               = "Stop"
	EventSubagentStart      = "SubagentStart"
	EventSubagentStop       = "SubagentStop"
	EventPreCompact         = "PreCompact"
	EventSessionEnd         = "SessionEnd"
)

// ParseFromStdin reads and parses the hook event from stdin
func ParseFromStdin() (*Event, error) {
	return ParseFromReader(os.Stdin)
}

// ParseFromReader reads and parses the hook event from any reader
func ParseFromReader(r io.Reader) (*Event, error) {
	data, err := io.ReadAll(r)
	if err != nil {
		return nil, err
	}
	return Parse(data)
}

// Parse parses JSON data into an Event
func Parse(data []byte) (*Event, error) {
	var event Event
	if err := json.Unmarshal(data, &event); err != nil {
		return nil, err
	}
	return &event, nil
}

// ProjectName extracts the project name from the working directory
func (e *Event) ProjectName() string {
	if e.Cwd == "" {
		// Fall back to CLAUDE_PROJECT_DIR env var
		if projectDir := os.Getenv("CLAUDE_PROJECT_DIR"); projectDir != "" {
			return filepath.Base(projectDir)
		}
		return "unknown"
	}
	return filepath.Base(e.Cwd)
}

// ProjectDir returns the project directory, preferring CLAUDE_PROJECT_DIR env var
func (e *Event) ProjectDir() string {
	if projectDir := os.Getenv("CLAUDE_PROJECT_DIR"); projectDir != "" {
		return projectDir
	}
	return e.Cwd
}

// IsIdlePrompt returns true if this is an idle prompt notification
func (e *Event) IsIdlePrompt() bool {
	return e.HookEventName == EventNotification &&
		(e.NotificationType == NotificationIdlePrompt ||
			// Handle the bug where notification_type may be missing
			(e.NotificationType == "" && e.Message != "" && e.Title == ""))
}

// IsPermissionPrompt returns true if this is a permission prompt notification
func (e *Event) IsPermissionPrompt() bool {
	return e.HookEventName == EventNotification &&
		e.NotificationType == NotificationPermissionPrompt
}

// IsRemote returns true if Claude Code is running in remote mode
func (e *Event) IsRemote() bool {
	return os.Getenv("CLAUDE_CODE_REMOTE") == "true"
}
