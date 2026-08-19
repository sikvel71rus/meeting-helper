package llm

import (
	"context"

	"github.com/sikvel71rus/meeting-helper/internal/model"
)

type Client interface {
	Summarize(ctx context.Context, transcript string) (string, error)
	Answer(ctx context.Context, question string, contexts []model.MeetingContext) (string, error)
}
