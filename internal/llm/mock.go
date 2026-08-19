package llm

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/sikvel71rus/meeting-helper/internal/model"
)

var ErrMockLLMFailure = errors.New("mock llm failure")

type MockClient struct{}

func NewMockClient() *MockClient {
	return &MockClient{}
}

func (c *MockClient) Summarize(ctx context.Context, transcript string) (string, error) {
	select {
	case <-ctx.Done():
		return "", ctx.Err()
	default:
	}
	if strings.Contains(strings.ToLower(transcript), "fail-llm") {
		return "", ErrMockLLMFailure
	}
	return fmt.Sprintf("Кратко: %s\nРешения: зафиксировать договоренности и следующие шаги.\nAction items: подготовить задачи, назначить ответственных, проверить сроки.\nРиски и вопросы: уточнить зависимости и открытые вопросы.", compact(transcript, 180)), nil
}

func (c *MockClient) Answer(ctx context.Context, question string, contexts []model.MeetingContext) (string, error) {
	select {
	case <-ctx.Done():
		return "", ctx.Err()
	default:
	}
	if strings.Contains(strings.ToLower(question), "fail-llm") {
		return "", ErrMockLLMFailure
	}
	if len(contexts) == 0 {
		return "В материалах встреч не найдено достаточно информации для ответа.", nil
	}
	var ids []string
	for _, item := range contexts {
		ids = append(ids, item.MeetingID)
	}
	return "По материалам встреч (" + strings.Join(ids, ", ") + "): договоренности и задачи нужно смотреть в транскрипции и выжимке; mock-клиент возвращает детерминированный ответ для демонстрации.", nil
}

func compact(text string, limit int) string {
	text = strings.Join(strings.Fields(text), " ")
	runes := []rune(text)
	if len(runes) <= limit {
		return text
	}
	return string(runes[:limit]) + "..."
}
