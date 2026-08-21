package model

type TaskStatus string

const (
	StatusCreated     TaskStatus = "created"
	StatusProcessing  TaskStatus = "processing"
	StatusTranscribed TaskStatus = "transcribed"
	StatusSummarized  TaskStatus = "summarized"
	StatusCompleted   TaskStatus = "completed"
	StatusFailed      TaskStatus = "failed"
)

func (s TaskStatus) String() string {
	return string(s)
}

func (s TaskStatus) Terminal() bool {
	return s == StatusCompleted || s == StatusFailed
}
