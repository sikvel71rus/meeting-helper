package config

import (
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"strconv"
	"time"
)

type Config struct {
	DatabaseDSN        string        `json:"database_dsn"`
	StorageDir         string        `json:"storage_dir"`
	UserID             string        `json:"meeting_user_id"`
	SpeechProvider     string        `json:"speech_provider"`
	LLMProvider        string        `json:"llm_provider"`
	OpenAIAPIKey       string        `json:"openai_api_key"`
	OpenAIModel        string        `json:"openai_model"`
	WorkerConcurrency  int           `json:"worker_concurrency"`
	WorkerPollInterval time.Duration `json:"worker_poll_interval"`
	WorkerLockTTL      time.Duration `json:"worker_lock_ttl"`
	MaxAttempts        int           `json:"max_attempts"`
	ClientTimeout      time.Duration `json:"client_timeout"`
	MaxUploadBytes     int64         `json:"max_upload_bytes"`
	ChatContextLimit   int           `json:"chat_context_limit"`
	SearchLanguage     string        `json:"search_language"`
	LogLevel           string        `json:"log_level"`
	JSONOutput         bool          `json:"json_output"`
	ConfigPath         string        `json:"-"`
}

type fileConfig struct {
	DatabaseDSN        *string `json:"database_dsn"`
	StorageDir         *string `json:"storage_dir"`
	UserID             *string `json:"meeting_user_id"`
	SpeechProvider     *string `json:"speech_provider"`
	LLMProvider        *string `json:"llm_provider"`
	OpenAIAPIKey       *string `json:"openai_api_key"`
	OpenAIModel        *string `json:"openai_model"`
	WorkerConcurrency  *int    `json:"worker_concurrency"`
	WorkerPollInterval *string `json:"worker_poll_interval"`
	WorkerLockTTL      *string `json:"worker_lock_ttl"`
	MaxAttempts        *int    `json:"max_attempts"`
	ClientTimeout      *string `json:"client_timeout"`
	MaxUploadBytes     *int64  `json:"max_upload_bytes"`
	ChatContextLimit   *int    `json:"chat_context_limit"`
	SearchLanguage     *string `json:"search_language"`
	LogLevel           *string `json:"log_level"`
}

type configOverlay struct {
	DatabaseDSN        *string
	StorageDir         *string
	UserID             *string
	SpeechProvider     *string
	LLMProvider        *string
	OpenAIAPIKey       *string
	OpenAIModel        *string
	WorkerConcurrency  *int
	WorkerPollInterval *time.Duration
	WorkerLockTTL      *time.Duration
	MaxAttempts        *int
	ClientTimeout      *time.Duration
	MaxUploadBytes     *int64
	ChatContextLimit   *int
	SearchLanguage     *string
	LogLevel           *string
	JSONOutput         *bool
}

func Default() Config {
	return Config{
		StorageDir:         "./storage",
		SpeechProvider:     "mock",
		LLMProvider:        "mock",
		OpenAIModel:        "gpt-5.6",
		WorkerConcurrency:  2,
		WorkerPollInterval: 2 * time.Second,
		WorkerLockTTL:      10 * time.Minute,
		MaxAttempts:        3,
		ClientTimeout:      30 * time.Second,
		MaxUploadBytes:     50 * 1024 * 1024,
		ChatContextLimit:   5,
		SearchLanguage:     "russian",
		LogLevel:           "info",
	}
}

func Parse(args []string) (Config, []string, error) {
	flagCfg := Default()
	flags := flag.NewFlagSet("meeting-helper", flag.ContinueOnError)
	flags.SetOutput(io.Discard)
	flags.StringVar(&flagCfg.ConfigPath, "config", "", "config file path")
	flags.StringVar(&flagCfg.ConfigPath, "c", "", "config file path")
	flags.StringVar(&flagCfg.DatabaseDSN, "database-dsn", flagCfg.DatabaseDSN, "PostgreSQL DSN")
	flags.StringVar(&flagCfg.StorageDir, "storage-dir", flagCfg.StorageDir, "upload storage directory")
	flags.StringVar(&flagCfg.UserID, "user-id", flagCfg.UserID, "meeting user id")
	flags.StringVar(&flagCfg.SpeechProvider, "speech-provider", flagCfg.SpeechProvider, "speech provider")
	flags.StringVar(&flagCfg.LLMProvider, "llm-provider", flagCfg.LLMProvider, "LLM provider")
	flags.StringVar(&flagCfg.OpenAIModel, "openai-model", flagCfg.OpenAIModel, "OpenAI model")
	flags.IntVar(&flagCfg.WorkerConcurrency, "worker-concurrency", flagCfg.WorkerConcurrency, "worker concurrency")
	flags.DurationVar(&flagCfg.WorkerPollInterval, "worker-poll-interval", flagCfg.WorkerPollInterval, "worker poll interval")
	flags.DurationVar(&flagCfg.WorkerLockTTL, "worker-lock-ttl", flagCfg.WorkerLockTTL, "worker lock TTL")
	flags.IntVar(&flagCfg.MaxAttempts, "max-attempts", flagCfg.MaxAttempts, "max task attempts")
	flags.DurationVar(&flagCfg.ClientTimeout, "client-timeout", flagCfg.ClientTimeout, "external client timeout")
	flags.Int64Var(&flagCfg.MaxUploadBytes, "max-upload-bytes", flagCfg.MaxUploadBytes, "max upload size")
	flags.IntVar(&flagCfg.ChatContextLimit, "chat-context-limit", flagCfg.ChatContextLimit, "chat context limit")
	flags.StringVar(&flagCfg.SearchLanguage, "search-language", flagCfg.SearchLanguage, "PostgreSQL search language")
	flags.StringVar(&flagCfg.LogLevel, "log-level", flagCfg.LogLevel, "log level")
	flags.BoolVar(&flagCfg.JSONOutput, "json", false, "print JSON output")
	if err := flags.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return flagCfg, []string{"--help"}, nil
		}
		return Config{}, nil, err
	}

	defined := map[string]bool{}
	flags.Visit(func(f *flag.Flag) {
		defined[f.Name] = true
	})

	cfg := Default()
	if envConfigPath := os.Getenv("CONFIG"); envConfigPath != "" {
		cfg.ConfigPath = envConfigPath
	} else if flagCfg.ConfigPath != "" {
		cfg.ConfigPath = flagCfg.ConfigPath
	}
	if cfg.ConfigPath != "" {
		fileOverlay, err := readFileOverlay(cfg.ConfigPath)
		if err != nil {
			return Config{}, nil, err
		}
		fileOverlay.applyTo(&cfg)
	}
	flagOverlay(flagCfg, defined).applyTo(&cfg)
	envOverlay().applyTo(&cfg)
	return cfg, flags.Args(), nil
}

func readFileOverlay(path string) (configOverlay, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return configOverlay{}, fmt.Errorf("read config file %q: %w", path, err)
	}
	var fc fileConfig
	if err := json.Unmarshal(data, &fc); err != nil {
		return configOverlay{}, fmt.Errorf("parse config file %q: %w", path, err)
	}
	overlay, err := fc.overlay()
	if err != nil {
		return configOverlay{}, fmt.Errorf("parse config file %q: %w", path, err)
	}
	return overlay, nil
}

func (fc fileConfig) overlay() (configOverlay, error) {
	workerPollInterval, err := durationPtr(fc.WorkerPollInterval)
	if err != nil {
		return configOverlay{}, err
	}
	workerLockTTL, err := durationPtr(fc.WorkerLockTTL)
	if err != nil {
		return configOverlay{}, err
	}
	clientTimeout, err := durationPtr(fc.ClientTimeout)
	if err != nil {
		return configOverlay{}, err
	}
	return configOverlay{
		DatabaseDSN:        fc.DatabaseDSN,
		StorageDir:         fc.StorageDir,
		UserID:             fc.UserID,
		SpeechProvider:     fc.SpeechProvider,
		LLMProvider:        fc.LLMProvider,
		OpenAIAPIKey:       fc.OpenAIAPIKey,
		OpenAIModel:        fc.OpenAIModel,
		WorkerConcurrency:  fc.WorkerConcurrency,
		WorkerPollInterval: workerPollInterval,
		WorkerLockTTL:      workerLockTTL,
		MaxAttempts:        fc.MaxAttempts,
		ClientTimeout:      clientTimeout,
		MaxUploadBytes:     fc.MaxUploadBytes,
		ChatContextLimit:   fc.ChatContextLimit,
		SearchLanguage:     fc.SearchLanguage,
		LogLevel:           fc.LogLevel,
	}, nil
}

func flagOverlay(flagCfg Config, defined map[string]bool) configOverlay {
	var overlay configOverlay
	if defined["database-dsn"] {
		overlay.DatabaseDSN = &flagCfg.DatabaseDSN
	}
	if defined["storage-dir"] {
		overlay.StorageDir = &flagCfg.StorageDir
	}
	if defined["user-id"] {
		overlay.UserID = &flagCfg.UserID
	}
	if defined["speech-provider"] {
		overlay.SpeechProvider = &flagCfg.SpeechProvider
	}
	if defined["llm-provider"] {
		overlay.LLMProvider = &flagCfg.LLMProvider
	}
	if defined["openai-model"] {
		overlay.OpenAIModel = &flagCfg.OpenAIModel
	}
	if defined["worker-concurrency"] {
		overlay.WorkerConcurrency = &flagCfg.WorkerConcurrency
	}
	if defined["worker-poll-interval"] {
		overlay.WorkerPollInterval = &flagCfg.WorkerPollInterval
	}
	if defined["worker-lock-ttl"] {
		overlay.WorkerLockTTL = &flagCfg.WorkerLockTTL
	}
	if defined["max-attempts"] {
		overlay.MaxAttempts = &flagCfg.MaxAttempts
	}
	if defined["client-timeout"] {
		overlay.ClientTimeout = &flagCfg.ClientTimeout
	}
	if defined["max-upload-bytes"] {
		overlay.MaxUploadBytes = &flagCfg.MaxUploadBytes
	}
	if defined["chat-context-limit"] {
		overlay.ChatContextLimit = &flagCfg.ChatContextLimit
	}
	if defined["search-language"] {
		overlay.SearchLanguage = &flagCfg.SearchLanguage
	}
	if defined["log-level"] {
		overlay.LogLevel = &flagCfg.LogLevel
	}
	if defined["json"] {
		overlay.JSONOutput = &flagCfg.JSONOutput
	}
	return overlay
}

func envOverlay() configOverlay {
	return configOverlay{
		DatabaseDSN:        stringEnv("DATABASE_DSN"),
		StorageDir:         stringEnv("STORAGE_DIR"),
		UserID:             stringEnv("MEETING_USER_ID"),
		SpeechProvider:     stringEnv("SPEECH_PROVIDER"),
		LLMProvider:        stringEnv("LLM_PROVIDER"),
		OpenAIAPIKey:       stringEnv("OPENAI_API_KEY"),
		OpenAIModel:        stringEnv("OPENAI_MODEL"),
		WorkerConcurrency:  intEnv("WORKER_CONCURRENCY"),
		WorkerPollInterval: durationEnv("WORKER_POLL_INTERVAL"),
		WorkerLockTTL:      durationEnv("WORKER_LOCK_TTL"),
		MaxAttempts:        intEnv("MAX_ATTEMPTS"),
		ClientTimeout:      durationEnv("CLIENT_TIMEOUT"),
		MaxUploadBytes:     int64Env("MAX_UPLOAD_BYTES"),
		ChatContextLimit:   intEnv("CHAT_CONTEXT_LIMIT"),
		SearchLanguage:     stringEnv("SEARCH_LANGUAGE"),
		LogLevel:           stringEnv("LOG_LEVEL"),
	}
}

func (o configOverlay) applyTo(cfg *Config) {
	set(&cfg.DatabaseDSN, o.DatabaseDSN)
	set(&cfg.StorageDir, o.StorageDir)
	set(&cfg.UserID, o.UserID)
	set(&cfg.SpeechProvider, o.SpeechProvider)
	set(&cfg.LLMProvider, o.LLMProvider)
	set(&cfg.OpenAIAPIKey, o.OpenAIAPIKey)
	set(&cfg.OpenAIModel, o.OpenAIModel)
	set(&cfg.WorkerConcurrency, o.WorkerConcurrency)
	set(&cfg.WorkerPollInterval, o.WorkerPollInterval)
	set(&cfg.WorkerLockTTL, o.WorkerLockTTL)
	set(&cfg.MaxAttempts, o.MaxAttempts)
	set(&cfg.ClientTimeout, o.ClientTimeout)
	set(&cfg.MaxUploadBytes, o.MaxUploadBytes)
	set(&cfg.ChatContextLimit, o.ChatContextLimit)
	set(&cfg.SearchLanguage, o.SearchLanguage)
	set(&cfg.LogLevel, o.LogLevel)
	set(&cfg.JSONOutput, o.JSONOutput)
}

func set[T any](dst *T, src *T) {
	if src != nil {
		*dst = *src
	}
}

func durationPtr(value *string) (*time.Duration, error) {
	if value == nil {
		return nil, nil
	}
	parsed, err := time.ParseDuration(*value)
	if err != nil {
		return nil, err
	}
	return &parsed, nil
}

func stringEnv(key string) *string {
	if value := os.Getenv(key); value != "" {
		return &value
	}
	return nil
}

func intEnv(key string) *int {
	if value := os.Getenv(key); value != "" {
		if parsed, err := strconv.Atoi(value); err == nil {
			return &parsed
		}
	}
	return nil
}

func int64Env(key string) *int64 {
	if value := os.Getenv(key); value != "" {
		if parsed, err := strconv.ParseInt(value, 10, 64); err == nil {
			return &parsed
		}
	}
	return nil
}

func durationEnv(key string) *time.Duration {
	if value := os.Getenv(key); value != "" {
		if parsed, err := time.ParseDuration(value); err == nil {
			return &parsed
		}
	}
	return nil
}
