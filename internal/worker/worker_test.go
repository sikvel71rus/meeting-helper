package worker

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/sikvel71rus/meeting-helper/internal/config"
	"github.com/sikvel71rus/meeting-helper/internal/model"
	"github.com/sikvel71rus/meeting-helper/internal/repository"
)

func TestProcessPersistsLLMFailure(t *testing.T) {
	store := &fakeWorkerStore{}
	w := New(store, fakeSpeech{text: "fail-llm"}, fakeWorkerLLM{err: errors.New("llm unavailable")}, config.Config{ClientTimeout: time.Second}, nil)

	w.Process(context.Background(), repository.TaskJob{
		Task:    model.ProcessingTask{ID: "task-1", MeetingID: "meeting-1"},
		Meeting: model.Meeting{ID: "meeting-1", StoredPath: "meeting.txt"},
	})

	if store.failedTaskID != "task-1" {
		t.Fatalf("failed task id = %q", store.failedTaskID)
	}
	if !strings.Contains(store.failedMessage, "llm unavailable") {
		t.Fatalf("failed message = %q", store.failedMessage)
	}
}

func TestProcessResumesFromExistingTranscript(t *testing.T) {
	store := &fakeWorkerStore{}
	existing := "already transcribed"
	w := New(store, fakeSpeech{err: errors.New("should not call speech")}, fakeWorkerLLM{summary: "summary"}, config.Config{ClientTimeout: time.Second}, nil)

	w.Process(context.Background(), repository.TaskJob{
		Task:       model.ProcessingTask{ID: "task-1", MeetingID: "meeting-1"},
		Meeting:    model.Meeting{ID: "meeting-1", StoredPath: "meeting.txt"},
		Transcript: &existing,
	})

	if store.savedTranscript {
		t.Fatal("transcript should not be saved again")
	}
	if !store.completed {
		t.Fatal("task should be completed")
	}
}

type fakeSpeech struct {
	text string
	err  error
}

func (f fakeSpeech) Transcribe(ctx context.Context, filePath string) (string, error) {
	if f.err != nil {
		return "", f.err
	}
	return f.text, nil
}

type fakeWorkerLLM struct {
	summary string
	err     error
}

func (f fakeWorkerLLM) Summarize(ctx context.Context, transcript string) (string, error) {
	if f.err != nil {
		return "", f.err
	}
	return f.summary, nil
}

func (f fakeWorkerLLM) Answer(ctx context.Context, question string, contexts []model.MeetingContext) (string, error) {
	return "", nil
}

type fakeWorkerStore struct {
	failedTaskID    string
	failedMessage   string
	savedTranscript bool
	completed       bool
}

func (f *fakeWorkerStore) AllocateMeetingID(ctx context.Context) (string, error) {
	return "", nil
}

func (f *fakeWorkerStore) GetOrCreateUser(ctx context.Context, externalID string) (model.User, error) {
	return model.User{}, nil
}

func (f *fakeWorkerStore) CreateMeetingWithTask(ctx context.Context, externalUserID, meetingID, originalFilename, storedPath string) (model.Meeting, model.ProcessingTask, error) {
	return model.Meeting{}, model.ProcessingTask{}, nil
}

func (f *fakeWorkerStore) ListMeetings(ctx context.Context, externalUserID string) ([]model.MeetingListItem, error) {
	return nil, nil
}

func (f *fakeWorkerStore) GetMeetingDetails(ctx context.Context, externalUserID, meetingID string) (model.MeetingDetails, error) {
	return model.MeetingDetails{}, nil
}

func (f *fakeWorkerStore) Search(ctx context.Context, externalUserID, query, language string, limit int) ([]model.SearchResult, error) {
	return nil, nil
}

func (f *fakeWorkerStore) GetMeetingContext(ctx context.Context, externalUserID, meetingID string) (model.MeetingContext, error) {
	return model.MeetingContext{}, nil
}

func (f *fakeWorkerStore) GetTopMeetingContexts(ctx context.Context, externalUserID, query, language string, limit int) ([]model.MeetingContext, error) {
	return nil, nil
}

func (f *fakeWorkerStore) SaveChatMessage(ctx context.Context, externalUserID string, meetingID *string, question, answer string, contextIDs []string) (model.ChatMessage, error) {
	return model.ChatMessage{}, nil
}

func (f *fakeWorkerStore) Health(ctx context.Context) (model.Health, error) {
	return model.Health{}, nil
}

func (f *fakeWorkerStore) ClaimTasks(ctx context.Context, workerID string, limit int, lockTTL time.Duration, maxAttempts int) ([]repository.TaskJob, error) {
	return nil, nil
}

func (f *fakeWorkerStore) SaveTranscript(ctx context.Context, taskID, meetingID, transcript string) error {
	f.savedTranscript = true
	return nil
}

func (f *fakeWorkerStore) SaveSummaryAndComplete(ctx context.Context, taskID, meetingID, summary string) error {
	f.completed = true
	return nil
}

func (f *fakeWorkerStore) FailTask(ctx context.Context, taskID string, errMessage string) error {
	f.failedTaskID = taskID
	f.failedMessage = errMessage
	return nil
}

func (f *fakeWorkerStore) RetryTask(ctx context.Context, externalUserID, meetingID string) (model.ProcessingTask, error) {
	return model.ProcessingTask{}, nil
}

func (f *fakeWorkerStore) Close() error {
	return nil
}
