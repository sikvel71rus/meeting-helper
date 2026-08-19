package cli

import (
	"fmt"

	"github.com/sikvel71rus/meeting-helper/internal/config"
	"github.com/sikvel71rus/meeting-helper/internal/llm"
	"github.com/sikvel71rus/meeting-helper/internal/logger"
	"github.com/sikvel71rus/meeting-helper/internal/repository"
	"github.com/sikvel71rus/meeting-helper/internal/service"
	"github.com/sikvel71rus/meeting-helper/internal/speech"
	"github.com/sikvel71rus/meeting-helper/internal/worker"
)

func openStore(cfg config.Config) (repository.Store, error) {
	if cfg.DatabaseDSN == "" {
		return nil, fmt.Errorf("DATABASE_DSN is required")
	}
	return repository.NewPostgresStore(cfg.DatabaseDSN)
}

func newSpeechClient(cfg config.Config) (speech.Client, error) {
	switch cfg.SpeechProvider {
	case "", "mock":
		return speech.NewMockClient(), nil
	default:
		return nil, fmt.Errorf("unsupported speech provider %q", cfg.SpeechProvider)
	}
}

func newLLMClient(cfg config.Config) (llm.Client, error) {
	switch cfg.LLMProvider {
	case "", "mock":
		return llm.NewMockClient(), nil
	case "openai":
		return llm.NewOpenAIClient(cfg.OpenAIAPIKey, cfg.OpenAIModel, cfg.ClientTimeout)
	default:
		return nil, fmt.Errorf("unsupported llm provider %q", cfg.LLMProvider)
	}
}

func newService(cfg config.Config) (*service.MeetingService, repository.Store, error) {
	store, err := openStore(cfg)
	if err != nil {
		return nil, nil, err
	}
	llmClient, err := newLLMClient(cfg)
	if err != nil {
		_ = store.Close()
		return nil, nil, err
	}
	return service.NewMeetingService(store, llmClient, cfg, logger.Log), store, nil
}

func newWorker(cfg config.Config) (*worker.Worker, repository.Store, error) {
	store, err := openStore(cfg)
	if err != nil {
		return nil, nil, err
	}
	speechClient, err := newSpeechClient(cfg)
	if err != nil {
		_ = store.Close()
		return nil, nil, err
	}
	llmClient, err := newLLMClient(cfg)
	if err != nil {
		_ = store.Close()
		return nil, nil, err
	}
	return worker.New(store, speechClient, llmClient, cfg, logger.Log), store, nil
}
