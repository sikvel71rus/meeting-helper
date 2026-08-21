package llm

import (
	"context"
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/sikvel71rus/meeting-helper/internal/model"
)

func TestMockClientSummarize(t *testing.T) {
	got, err := NewMockClient().Summarize(context.Background(), "обсудили релиз")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(got, "Кратко") || !strings.Contains(got, "Action items") {
		t.Fatalf("unexpected summary: %q", got)
	}
}

func TestMockClientSummarizeKeepsValidUTF8(t *testing.T) {
	transcript := strings.Repeat("обсудили релиз и задачи. ", 20)
	got, err := NewMockClient().Summarize(context.Background(), transcript)
	if err != nil {
		t.Fatal(err)
	}
	if !utf8.ValidString(got) {
		t.Fatalf("summary is not valid utf8: %q", got)
	}
}

func TestMockClientAnswerNoContext(t *testing.T) {
	got, err := NewMockClient().Answer(context.Background(), "что решили?", nil)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(strings.ToLower(got), "не найдено достаточно информации") {
		t.Fatalf("unexpected answer: %q", got)
	}
}

func TestMockClientAnswerIncludesContextIDs(t *testing.T) {
	got, err := NewMockClient().Answer(context.Background(), "что решили?", []model.MeetingContext{{MeetingID: "m1"}})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(got, "m1") {
		t.Fatalf("unexpected answer: %q", got)
	}
}
