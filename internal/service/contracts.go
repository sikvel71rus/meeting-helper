package service

import (
	"context"

	"github.com/sikvel71rus/meeting-helper/internal/model"
)

type MeetingFacade interface {
	Start(ctx context.Context, externalUserID string) (model.User, error)
	Load(ctx context.Context, externalUserID, sourcePath string) (LoadResult, error)
	List(ctx context.Context, externalUserID string) ([]model.MeetingListItem, error)
	Status(ctx context.Context, externalUserID, meetingID string) (model.MeetingDetails, error)
	Get(ctx context.Context, externalUserID, meetingID string) (model.MeetingDetails, error)
	Find(ctx context.Context, externalUserID, query string, limit int) ([]model.SearchResult, error)
	Chat(ctx context.Context, externalUserID string, meetingID *string, question string) (ChatResult, error)
	Retry(ctx context.Context, externalUserID, meetingID string) (model.ProcessingTask, error)
	Health(ctx context.Context) (model.Health, error)
}

type LoadResult struct {
	Meeting model.Meeting        `json:"meeting"`
	Task    model.ProcessingTask `json:"task"`
}

type ChatResult struct {
	Answer            string   `json:"answer"`
	MeetingID         *string  `json:"meeting_id,omitempty"`
	ContextMeetingIDs []string `json:"context_meeting_ids"`
}
