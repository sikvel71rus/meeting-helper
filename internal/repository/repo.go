package repository

import (
	"context"
	"errors"
	"time"

	"github.com/sikvel71rus/meeting-helper/internal/model"
)

var (
	ErrNotFound            = errors.New("not found")
	ErrInvalidStatus       = errors.New("invalid status")
	ErrMaxAttemptsExceeded = errors.New("max attempts exceeded")
)

type Store interface {
	AllocateMeetingID(ctx context.Context) (string, error)
	GetOrCreateUser(ctx context.Context, externalID string) (model.User, error)
	CreateMeetingWithTask(ctx context.Context, externalUserID, meetingID, originalFilename, storedPath string) (model.Meeting, model.ProcessingTask, error)
	ListMeetings(ctx context.Context, externalUserID string) ([]model.MeetingListItem, error)
	GetMeetingDetails(ctx context.Context, externalUserID, meetingID string) (model.MeetingDetails, error)
	Search(ctx context.Context, externalUserID, query, language string, limit int) ([]model.SearchResult, error)
	GetMeetingContext(ctx context.Context, externalUserID, meetingID string) (model.MeetingContext, error)
	GetTopMeetingContexts(ctx context.Context, externalUserID, query, language string, limit int) ([]model.MeetingContext, error)
	SaveChatMessage(ctx context.Context, externalUserID string, meetingID *string, question, answer string, contextIDs []string) (model.ChatMessage, error)
	Health(ctx context.Context) (model.Health, error)
	ClaimTasks(ctx context.Context, workerID string, limit int, lockTTL time.Duration, maxAttempts int) ([]TaskJob, error)
	SaveTranscript(ctx context.Context, taskID, meetingID, transcript string) error
	SaveSummaryAndComplete(ctx context.Context, taskID, meetingID, summary string) error
	FailTask(ctx context.Context, taskID string, errMessage string) error
	RetryTask(ctx context.Context, externalUserID, meetingID string) (model.ProcessingTask, error)
	Close() error
}

type TaskJob struct {
	Task       model.ProcessingTask
	Meeting    model.Meeting
	Transcript *string
}
