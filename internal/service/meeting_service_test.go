package service

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"testing"
	"time"

	"github.com/sikvel71rus/meeting-helper/internal/config"
	"github.com/sikvel71rus/meeting-helper/internal/model"
	"github.com/sikvel71rus/meeting-helper/internal/repository"
)

func TestMeetingServiceLoadCopiesFileAndCreatesTask(t *testing.T) {
	store := newFakeStore()
	dir := t.TempDir()
	source := filepath.Join(dir, "meeting.txt")
	if err := os.WriteFile(source, []byte("transcript"), 0o644); err != nil {
		t.Fatal(err)
	}

	svc := NewMeetingService(store, fakeLLM{}, config.Config{StorageDir: dir, MaxUploadBytes: 1024, ChatContextLimit: 5, SearchLanguage: "russian"}, nil)
	got, err := svc.Load(context.Background(), "user-1", source)
	if err != nil {
		t.Fatal(err)
	}

	if got.Meeting.ID != "meeting-1" {
		t.Fatalf("meeting id = %q", got.Meeting.ID)
	}
	if _, err := os.Stat(got.Meeting.StoredPath); err != nil {
		t.Fatalf("stored file missing: %v", err)
	}
	if got.Task.Status != model.StatusCreated {
		t.Fatalf("status = %s", got.Task.Status)
	}
	if store.createdForUser != "user-1" {
		t.Fatalf("createdForUser = %q", store.createdForUser)
	}
}

func TestMeetingServiceRejectsUnsupportedFile(t *testing.T) {
	store := newFakeStore()
	source := filepath.Join(t.TempDir(), "meeting.exe")
	if err := os.WriteFile(source, []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}

	svc := NewMeetingService(store, fakeLLM{}, config.Default(), nil)
	_, err := svc.Load(context.Background(), "user-1", source)
	if !errors.Is(err, ErrUnsupportedFile) {
		t.Fatalf("err = %v", err)
	}
}

func TestMeetingServiceChatSavesHistory(t *testing.T) {
	store := newFakeStore()
	svc := NewMeetingService(store, fakeLLM{}, config.Config{ChatContextLimit: 5, SearchLanguage: "russian"}, nil)
	meetingID := "meeting-1"

	got, err := svc.Chat(context.Background(), "user-1", &meetingID, "что решили?")
	if err != nil {
		t.Fatal(err)
	}

	if got.Answer != "answer" {
		t.Fatalf("answer = %q", got.Answer)
	}
	if !reflect.DeepEqual([]string{"meeting-1"}, got.ContextMeetingIDs) {
		t.Fatalf("context ids = %#v", got.ContextMeetingIDs)
	}
	if store.savedQuestion != "что решили?" {
		t.Fatalf("saved question = %q", store.savedQuestion)
	}
}

type fakeLLM struct{}

func (f fakeLLM) Summarize(ctx context.Context, transcript string) (string, error) {
	return "summary", nil
}

func (f fakeLLM) Answer(ctx context.Context, question string, contexts []model.MeetingContext) (string, error) {
	return "answer", nil
}

type fakeStore struct {
	createdForUser string
	savedQuestion  string
}

func newFakeStore() *fakeStore {
	return &fakeStore{}
}

func (f *fakeStore) AllocateMeetingID(ctx context.Context) (string, error) {
	return "meeting-1", nil
}

func (f *fakeStore) GetOrCreateUser(ctx context.Context, externalID string) (model.User, error) {
	return model.User{ID: "user-id", ExternalID: externalID, CreatedAt: time.Now()}, nil
}

func (f *fakeStore) CreateMeetingWithTask(ctx context.Context, externalUserID, meetingID, originalFilename, storedPath string) (model.Meeting, model.ProcessingTask, error) {
	f.createdForUser = externalUserID
	return model.Meeting{ID: meetingID, UserID: "user-id", OriginalFilename: originalFilename, StoredPath: storedPath}, model.ProcessingTask{ID: "task-1", MeetingID: meetingID, Status: model.StatusCreated}, nil
}

func (f *fakeStore) ListMeetings(ctx context.Context, externalUserID string) ([]model.MeetingListItem, error) {
	return nil, nil
}

func (f *fakeStore) GetMeetingDetails(ctx context.Context, externalUserID, meetingID string) (model.MeetingDetails, error) {
	return model.MeetingDetails{}, nil
}

func (f *fakeStore) Search(ctx context.Context, externalUserID, query, language string, limit int) ([]model.SearchResult, error) {
	return nil, nil
}

func (f *fakeStore) GetMeetingContext(ctx context.Context, externalUserID, meetingID string) (model.MeetingContext, error) {
	if meetingID != "meeting-1" {
		return model.MeetingContext{}, repository.ErrNotFound
	}
	return model.MeetingContext{MeetingID: meetingID, Transcript: "text", Summary: "summary"}, nil
}

func (f *fakeStore) GetTopMeetingContexts(ctx context.Context, externalUserID, query, language string, limit int) ([]model.MeetingContext, error) {
	return []model.MeetingContext{{MeetingID: "meeting-1", Transcript: "text"}}, nil
}

func (f *fakeStore) SaveChatMessage(ctx context.Context, externalUserID string, meetingID *string, question, answer string, contextIDs []string) (model.ChatMessage, error) {
	f.savedQuestion = question
	return model.ChatMessage{ID: "chat-1", Question: question, Answer: answer, ContextMeetingIDs: contextIDs}, nil
}

func (f *fakeStore) Health(ctx context.Context) (model.Health, error) {
	return model.Health{DatabaseOK: true}, nil
}

func (f *fakeStore) ClaimTasks(ctx context.Context, workerID string, limit int, lockTTL time.Duration, maxAttempts int) ([]repository.TaskJob, error) {
	return nil, nil
}

func (f *fakeStore) SaveTranscript(ctx context.Context, taskID, meetingID, transcript string) error {
	return nil
}

func (f *fakeStore) SaveSummaryAndComplete(ctx context.Context, taskID, meetingID, summary string) error {
	return nil
}

func (f *fakeStore) FailTask(ctx context.Context, taskID string, errMessage string) error {
	return nil
}

func (f *fakeStore) RetryTask(ctx context.Context, externalUserID, meetingID string) (model.ProcessingTask, error) {
	return model.ProcessingTask{}, nil
}

func (f *fakeStore) Close() error {
	return nil
}
