package model

import "time"

type User struct {
	ID         string    `json:"id"`
	ExternalID string    `json:"external_id"`
	CreatedAt  time.Time `json:"created_at"`
}

type Meeting struct {
	ID               string    `json:"meeting_id"`
	UserID           string    `json:"user_id"`
	OriginalFilename string    `json:"original_filename"`
	StoredPath       string    `json:"stored_path"`
	CreatedAt        time.Time `json:"created_at"`
	UpdatedAt        time.Time `json:"updated_at"`
}

type ProcessingTask struct {
	ID          string     `json:"task_id"`
	MeetingID   string     `json:"meeting_id"`
	Status      TaskStatus `json:"status"`
	Attempts    int        `json:"attempts"`
	LockedBy    *string    `json:"locked_by,omitempty"`
	LockedUntil *time.Time `json:"locked_until,omitempty"`
	LastError   *string    `json:"last_error,omitempty"`
	CreatedAt   time.Time  `json:"created_at"`
	UpdatedAt   time.Time  `json:"updated_at"`
	CompletedAt *time.Time `json:"completed_at,omitempty"`
}

type MeetingListItem struct {
	MeetingID        string     `json:"meeting_id"`
	TaskID           string     `json:"task_id"`
	OriginalFilename string     `json:"original_filename"`
	Status           TaskStatus `json:"status"`
	Summary          *string    `json:"summary,omitempty"`
	CreatedAt        time.Time  `json:"created_at"`
	UpdatedAt        time.Time  `json:"updated_at"`
}

type MeetingDetails struct {
	Meeting    Meeting        `json:"meeting"`
	Task       ProcessingTask `json:"task"`
	Transcript *string        `json:"transcript,omitempty"`
	Summary    *string        `json:"summary,omitempty"`
}

type SearchResult struct {
	MeetingID        string     `json:"meeting_id"`
	OriginalFilename string     `json:"original_filename"`
	Status           TaskStatus `json:"status"`
	Snippet          string     `json:"snippet"`
	Rank             float64    `json:"rank"`
	CreatedAt        time.Time  `json:"created_at"`
}

type MeetingContext struct {
	MeetingID  string
	Transcript string
	Summary    string
}

type ChatMessage struct {
	ID                string    `json:"id"`
	UserID            string    `json:"user_id"`
	MeetingID         *string   `json:"meeting_id,omitempty"`
	Question          string    `json:"question"`
	Answer            string    `json:"answer"`
	ContextMeetingIDs []string  `json:"context_meeting_ids"`
	CreatedAt         time.Time `json:"created_at"`
}

type Health struct {
	DatabaseOK bool           `json:"database_ok"`
	Tasks      map[string]int `json:"tasks"`
}
