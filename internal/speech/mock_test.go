package speech

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"
)

func TestMockClientReadsTextFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "meeting.txt")
	if err := os.WriteFile(path, []byte("hello transcript"), 0o644); err != nil {
		t.Fatal(err)
	}

	got, err := NewMockClient().Transcribe(context.Background(), path)
	if err != nil {
		t.Fatal(err)
	}
	if got != "hello transcript" {
		t.Fatalf("transcript = %q", got)
	}
}

func TestMockClientCanFail(t *testing.T) {
	_, err := NewMockClient().Transcribe(context.Background(), "fail-speech.txt")
	if !errors.Is(err, ErrMockSpeechFailure) {
		t.Fatalf("err = %v", err)
	}
}
