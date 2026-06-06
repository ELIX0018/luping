package main

import (
	"encoding/json"
	"fmt"
	"os"
	"time"
)

// ActionType defines what kind of action was recorded
type ActionType string

const (
	ActionClick      ActionType = "click"
	ActionDoubleClick ActionType = "double_click"
	ActionRightClick ActionType = "right_click"
	ActionType_Input ActionType = "input"
	ActionKeyPress   ActionType = "key_press"
	ActionWaitWindow ActionType = "wait_window"
	ActionWaitClose  ActionType = "wait_close"
	ActionDelay      ActionType = "delay"
)

// ElementInfo stores UI element identification info
type ElementInfo struct {
	AutomationId string `json:"automation_id,omitempty"`
	Name         string `json:"name,omitempty"`
	ClassName    string `json:"class_name,omitempty"`
	ControlType  int32  `json:"control_type,omitempty"`
	ControlTypeS string `json:"control_type_str,omitempty"`
	DlgCtrlId    int32  `json:"dlg_ctrl_id,omitempty"`
	// Window context for finding the parent window
	WindowTitle  string `json:"window_title,omitempty"`
	WindowClass  string `json:"window_class,omitempty"`
	// Relative position within the control (percentage)
	RelX float64 `json:"rel_x,omitempty"`
	RelY float64 `json:"rel_y,omitempty"`
	// Absolute coordinates as fallback
	AbsX int32 `json:"abs_x"`
	AbsY int32 `json:"abs_y"`
	// Index among siblings with same properties (for disambiguation)
	SiblingIndex int `json:"sibling_index,omitempty"`
}

// RecordedAction represents a single recorded action
type RecordedAction struct {
	Type      ActionType  `json:"type"`
	Element   ElementInfo `json:"element"`
	Timestamp time.Time   `json:"timestamp"`
	// For input actions
	Text string `json:"text,omitempty"`
	// For key press actions
	VKey uint32 `json:"vkey,omitempty"`
	// For delay actions
	DelayMs int64 `json:"delay_ms,omitempty"`
	// For wait window actions
	WaitWindowTitle string `json:"wait_window_title,omitempty"`
	WaitWindowClass string `json:"wait_window_class,omitempty"`
	WaitTimeout     int64  `json:"wait_timeout_ms,omitempty"`
}

// Recording stores a full recording session
type Recording struct {
	Name      string           `json:"name"`
	CreatedAt time.Time        `json:"created_at"`
	Actions   []RecordedAction `json:"actions"`
	// Initial state check
	InitialWindow      string `json:"initial_window,omitempty"`
	InitialWindowClass string `json:"initial_window_class,omitempty"`
}

// SaveRecording saves a recording to a JSON file
func SaveRecording(rec *Recording, filename string) error {
	data, err := json.MarshalIndent(rec, "", "  ")
	if err != nil {
		return fmt.Errorf("marshal recording: %w", err)
	}
	return os.WriteFile(filename, data, 0644)
}

// LoadRecording loads a recording from a JSON file
func LoadRecording(filename string) (*Recording, error) {
	data, err := os.ReadFile(filename)
	if err != nil {
		return nil, fmt.Errorf("read recording file: %w", err)
	}
	var rec Recording
	if err := json.Unmarshal(data, &rec); err != nil {
		return nil, fmt.Errorf("unmarshal recording: %w", err)
	}
	return &rec, nil
}

// GetRecordingFilePath returns the default recording file path
func GetRecordingFilePath() string {
	exe, _ := os.Executable()
	dir := ""
	for i := len(exe) - 1; i >= 0; i-- {
		if exe[i] == '\\' || exe[i] == '/' {
			dir = exe[:i]
			break
		}
	}
	if dir == "" {
		dir = "."
	}
	return dir + "\\recording.json"
}
