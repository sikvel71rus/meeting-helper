package repository

import (
	"context"
	"errors"
	"os"
	"testing"

	"github.com/sikvel71rus/meeting-helper/internal/model"
)

func TestPostgresStoreIntegration(t *testing.T) {
	dsn := os.Getenv("TEST_DATABASE_DSN")
	if dsn == "" {
		t.Skip("TEST_DATABASE_DSN is not set")
	}

	store, err := NewPostgresStore(dsn)
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()

	ctx := context.Background()
	_, err = store.db.ExecContext(ctx, `
		TRUNCATE chat_messages, status_history, summaries, transcripts, processing_tasks, meetings, users RESTART IDENTITY CASCADE
	`)
	if err != nil {
		t.Fatal(err)
	}

	meetingID, err := store.AllocateMeetingID(ctx)
	if err != nil {
		t.Fatal(err)
	}
	meeting, task, err := store.CreateMeetingWithTask(ctx, "user-1", meetingID, "demo.txt", "/tmp/demo.txt")
	if err != nil {
		t.Fatal(err)
	}
	if task.Status != model.StatusCreated {
		t.Fatalf("status = %s", task.Status)
	}

	jobs, err := store.ClaimTasks(ctx, "test-worker", 1, 0, 3)
	if err != nil {
		t.Fatal(err)
	}
	if len(jobs) != 1 {
		t.Fatalf("jobs len = %d", len(jobs))
	}
	if jobs[0].Meeting.ID != meeting.ID {
		t.Fatalf("meeting id = %q", jobs[0].Meeting.ID)
	}
	if jobs[0].Task.Attempts != 1 {
		t.Fatalf("attempts = %d", jobs[0].Task.Attempts)
	}

	if err := store.SaveTranscript(ctx, task.ID, meeting.ID, "обсудили релиз и сроки"); err != nil {
		t.Fatal(err)
	}
	if err := store.SaveSummaryAndComplete(ctx, task.ID, meeting.ID, "Кратко: релиз"); err != nil {
		t.Fatal(err)
	}

	found, err := store.Search(ctx, "user-1", "релиз", "russian", 5)
	if err != nil {
		t.Fatal(err)
	}
	if len(found) == 0 {
		t.Fatal("expected search results")
	}

	foreign, err := store.GetMeetingDetails(ctx, "user-2", meeting.ID)
	if !errors.Is(err, ErrNotFound) {
		t.Fatalf("err = %v", err)
	}
	if foreign.Meeting.ID != "" {
		t.Fatalf("foreign meeting id = %q", foreign.Meeting.ID)
	}
}
