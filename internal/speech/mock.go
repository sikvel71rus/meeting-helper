package speech

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
)

var ErrMockSpeechFailure = errors.New("mock speech failure")

type MockClient struct{}

func NewMockClient() *MockClient {
	return &MockClient{}
}

func (c *MockClient) Transcribe(ctx context.Context, filePath string) (string, error) {
	select {
	case <-ctx.Done():
		return "", ctx.Err()
	default:
	}

	if strings.Contains(strings.ToLower(filepath.Base(filePath)), "fail-speech") {
		return "", ErrMockSpeechFailure
	}

	ext := strings.ToLower(filepath.Ext(filePath))
	if ext == ".txt" || ext == ".md" {
		data, err := os.ReadFile(filePath)
		if err != nil {
			return "", err
		}
		text := strings.TrimSpace(string(data))
		if strings.Contains(strings.ToLower(text), "fail-speech") {
			return "", ErrMockSpeechFailure
		}
		return text, nil
	}

	return "Обсудили статус релиза, договорились подготовить список задач, проверить риски и синхронизироваться в пятницу.", nil
}
