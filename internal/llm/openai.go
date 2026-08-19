package llm

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/openai/openai-go/v3"
	"github.com/openai/openai-go/v3/option"
	"github.com/openai/openai-go/v3/responses"
	"github.com/sikvel71rus/meeting-helper/internal/model"
)

var ErrMissingAPIKey = errors.New("missing OpenAI API key")

type OpenAIClient struct {
	client  openAIResponder
	model   string
	timeout time.Duration
}

type openAIResponder interface {
	New(ctx context.Context, body responses.ResponseNewParams, opts ...option.RequestOption) (*responses.Response, error)
}

func NewOpenAIClient(apiKey, modelName string, timeout time.Duration) (*OpenAIClient, error) {
	if strings.TrimSpace(apiKey) == "" {
		return nil, ErrMissingAPIKey
	}
	if strings.TrimSpace(modelName) == "" {
		modelName = "gpt-5.6"
	}
	client := openai.NewClient(option.WithAPIKey(apiKey))
	return &OpenAIClient{
		client:  &client.Responses,
		model:   modelName,
		timeout: timeout,
	}, nil
}

func NewOpenAIClientWithResponder(responder openAIResponder, modelName string, timeout time.Duration) *OpenAIClient {
	return &OpenAIClient{client: responder, model: modelName, timeout: timeout}
}

func (c *OpenAIClient) Summarize(ctx context.Context, transcript string) (string, error) {
	prompt := "Сделай краткую выжимку встречи на языке материалов. Используй секции: Кратко, Решения, Action items, Риски и вопросы.\n\nТранскрипция:\n" + transcript
	return c.generate(ctx, prompt)
}

func (c *OpenAIClient) Answer(ctx context.Context, question string, contexts []model.MeetingContext) (string, error) {
	var b strings.Builder
	b.WriteString("Ответь только по материалам встреч. Если ответа нет в контексте, прямо скажи, что в материалах недостаточно информации. Отвечай на языке вопроса или материалов.\n\n")
	b.WriteString("Вопрос: ")
	b.WriteString(question)
	b.WriteString("\n\nМатериалы:\n")
	for _, item := range contexts {
		b.WriteString("Meeting ID: ")
		b.WriteString(item.MeetingID)
		b.WriteString("\nSummary:\n")
		b.WriteString(item.Summary)
		b.WriteString("\nTranscript:\n")
		b.WriteString(item.Transcript)
		b.WriteString("\n\n")
	}
	return c.generate(ctx, b.String())
}

func (c *OpenAIClient) generate(ctx context.Context, prompt string) (string, error) {
	if c.timeout > 0 {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, c.timeout)
		defer cancel()
	}
	resp, err := c.client.New(ctx, responses.ResponseNewParams{
		Input: responses.ResponseNewParamsInputUnion{OfString: openai.String(prompt)},
		Model: openai.ChatModel(c.model),
	})
	if err != nil {
		return "", err
	}
	return strings.TrimSpace(resp.OutputText()), nil
}
