package llm

import (
	"context"
	"encoding/json"
	"errors"
	"testing"
	"time"

	"github.com/openai/openai-go/v3/option"
	"github.com/openai/openai-go/v3/responses"
)

type fakeResponder struct {
	body responses.ResponseNewParams
}

func (f *fakeResponder) New(ctx context.Context, body responses.ResponseNewParams, opts ...option.RequestOption) (*responses.Response, error) {
	f.body = body
	var resp responses.Response
	err := json.Unmarshal([]byte(`{
		"output": [
			{"type": "message", "content": [{"type": "output_text", "text": "ok"}]}
		]
	}`), &resp)
	return &resp, err
}

func TestOpenAIClientRequiresAPIKey(t *testing.T) {
	_, err := NewOpenAIClient("", "gpt-5.6", time.Second)
	if !errors.Is(err, ErrMissingAPIKey) {
		t.Fatalf("err = %v", err)
	}
}

func TestOpenAIClientUsesResponderWithoutNetwork(t *testing.T) {
	responder := &fakeResponder{}
	client := NewOpenAIClientWithResponder(responder, "gpt-test", time.Second)

	got, err := client.Summarize(context.Background(), "meeting text")
	if err != nil {
		t.Fatal(err)
	}
	if got != "ok" {
		t.Fatalf("got = %q", got)
	}
	if responder.body.Input.OfString.Value == "" {
		t.Fatal("prompt was not sent")
	}
}
