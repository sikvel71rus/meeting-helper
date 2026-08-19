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
	cfg := Default()
	flags := flag.NewFlagSet("meeting-helper", flag.ContinueOnError)
	flags.SetOutput(io.Discard)
	flags.StringVar(&cfg.ConfigPath, "config", "", "config file path")
	flags.StringVar(&cfg.ConfigPath, "c", "", "config file path")
	flags.StringVar(&cfg.DatabaseDSN, "database-dsn", cfg.DatabaseDSN, "PostgreSQL DSN")
	flags.StringVar(&cfg.StorageDir, "storage-dir", cfg.StorageDir, "upload storage directory")
	flags.StringVar(&cfg.UserID, "user-id", cfg.UserID, "meeting user id")
	flags.StringVar(&cfg.SpeechProvider, "speech-provider", cfg.SpeechProvider, "speech provider")
	flags.StringVar(&cfg.LLMProvider, "llm-provider", cfg.LLMProvider, "LLM provider")
	flags.StringVar(&cfg.OpenAIModel, "openai-model", cfg.OpenAIModel, "OpenAI model")
	flags.IntVar(&cfg.WorkerConcurrency, "worker-concurrency", cfg.WorkerConcurrency, "worker concurrency")
	flags.DurationVar(&cfg.WorkerPollInterval, "worker-poll-interval", cfg.WorkerPollInterval, "worker poll interval")
	flags.DurationVar(&cfg.WorkerLockTTL, "worker-lock-ttl", cfg.WorkerLockTTL, "worker lock TTL")
	flags.IntVar(&cfg.MaxAttempts, "max-attempts", cfg.MaxAttempts, "max task attempts")
	flags.DurationVar(&cfg.ClientTimeout, "client-timeout", cfg.ClientTimeout, "external client timeout")
	flags.Int64Var(&cfg.MaxUploadBytes, "max-upload-bytes", cfg.MaxUploadBytes, "max upload size")
	flags.IntVar(&cfg.ChatContextLimit, "chat-context-limit", cfg.ChatContextLimit, "chat context limit")
	flags.StringVar(&cfg.SearchLanguage, "search-language", cfg.SearchLanguage, "PostgreSQL search language")
	flags.StringVar(&cfg.LogLevel, "log-level", cfg.LogLevel, "log level")
	flags.BoolVar(&cfg.JSONOutput, "json", false, "print JSON output")
	if err := flags.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return cfg, []string{"--help"}, nil
		}
		return Config{}, nil, err
	}

	flagCfg := cfg
	defined := map[string]bool{}
	flags.Visit(func(f *flag.Flag) {
		defined[f.Name] = true
	})

	cfg = Default()
	if envConfigPath := os.Getenv("CONFIG"); envConfigPath != "" {
		cfg.ConfigPath = envConfigPath
	} else if flagCfg.ConfigPath != "" {
		cfg.ConfigPath = flagCfg.ConfigPath
	}
	if cfg.ConfigPath != "" {
		if err := applyFile(&cfg, cfg.ConfigPath); err != nil {
			return Config{}, nil, err
		}
	}
	applyFlags(&cfg, flagCfg, defined)
	applyEnv(&cfg)
	return cfg, flags.Args(), nil
}

func applyFile(cfg *Config, path string) error {
	data, err := os.ReadFile(path)
	if err != nil {
		return fmt.Errorf("read config file %q: %w", path, err)
	}
	var fc fileConfig
	if err := json.Unmarshal(data, &fc); err != nil {
		return fmt.Errorf("parse config file %q: %w", path, err)
	}
	if fc.DatabaseDSN != nil {
		cfg.DatabaseDSN = *fc.DatabaseDSN
	}
	if fc.StorageDir != nil {
		cfg.StorageDir = *fc.StorageDir
	}
	if fc.UserID != nil {
		cfg.UserID = *fc.UserID
	}
	if fc.SpeechProvider != nil {
		cfg.SpeechProvider = *fc.SpeechProvider
	}
	if fc.LLMProvider != nil {
		cfg.LLMProvider = *fc.LLMProvider
	}
	if fc.OpenAIAPIKey != nil {
		cfg.OpenAIAPIKey = *fc.OpenAIAPIKey
	}
	if fc.OpenAIModel != nil {
		cfg.OpenAIModel = *fc.OpenAIModel
	}
	if fc.WorkerConcurrency != nil {
		cfg.WorkerConcurrency = *fc.WorkerConcurrency
	}
	if fc.WorkerPollInterval != nil {
		d, err := time.ParseDuration(*fc.WorkerPollInterval)
		if err != nil {
			return err
		}
		cfg.WorkerPollInterval = d
	}
	if fc.WorkerLockTTL != nil {
		d, err := time.ParseDuration(*fc.WorkerLockTTL)
		if err != nil {
			return err
		}
		cfg.WorkerLockTTL = d
	}
	if fc.MaxAttempts != nil {
		cfg.MaxAttempts = *fc.MaxAttempts
	}
	if fc.ClientTimeout != nil {
		d, err := time.ParseDuration(*fc.ClientTimeout)
		if err != nil {
			return err
		}
		cfg.ClientTimeout = d
	}
	if fc.MaxUploadBytes != nil {
		cfg.MaxUploadBytes = *fc.MaxUploadBytes
	}
	if fc.ChatContextLimit != nil {
		cfg.ChatContextLimit = *fc.ChatContextLimit
	}
	if fc.SearchLanguage != nil {
		cfg.SearchLanguage = *fc.SearchLanguage
	}
	if fc.LogLevel != nil {
		cfg.LogLevel = *fc.LogLevel
	}
	return nil
}

func applyFlags(cfg *Config, flagCfg Config, defined map[string]bool) {
	if defined["database-dsn"] {
		cfg.DatabaseDSN = flagCfg.DatabaseDSN
	}
	if defined["storage-dir"] {
		cfg.StorageDir = flagCfg.StorageDir
	}
	if defined["user-id"] {
		cfg.UserID = flagCfg.UserID
	}
	if defined["speech-provider"] {
		cfg.SpeechProvider = flagCfg.SpeechProvider
	}
	if defined["llm-provider"] {
		cfg.LLMProvider = flagCfg.LLMProvider
	}
	if defined["openai-model"] {
		cfg.OpenAIModel = flagCfg.OpenAIModel
	}
	if defined["worker-concurrency"] {
		cfg.WorkerConcurrency = flagCfg.WorkerConcurrency
	}
	if defined["worker-poll-interval"] {
		cfg.WorkerPollInterval = flagCfg.WorkerPollInterval
	}
	if defined["worker-lock-ttl"] {
		cfg.WorkerLockTTL = flagCfg.WorkerLockTTL
	}
	if defined["max-attempts"] {
		cfg.MaxAttempts = flagCfg.MaxAttempts
	}
	if defined["client-timeout"] {
		cfg.ClientTimeout = flagCfg.ClientTimeout
	}
	if defined["max-upload-bytes"] {
		cfg.MaxUploadBytes = flagCfg.MaxUploadBytes
	}
	if defined["chat-context-limit"] {
		cfg.ChatContextLimit = flagCfg.ChatContextLimit
	}
	if defined["search-language"] {
		cfg.SearchLanguage = flagCfg.SearchLanguage
	}
	if defined["log-level"] {
		cfg.LogLevel = flagCfg.LogLevel
	}
	if defined["json"] {
		cfg.JSONOutput = flagCfg.JSONOutput
	}
}

func applyEnv(cfg *Config) {
	applyStringEnv(&cfg.DatabaseDSN, "DATABASE_DSN")
	applyStringEnv(&cfg.StorageDir, "STORAGE_DIR")
	applyStringEnv(&cfg.UserID, "MEETING_USER_ID")
	applyStringEnv(&cfg.SpeechProvider, "SPEECH_PROVIDER")
	applyStringEnv(&cfg.LLMProvider, "LLM_PROVIDER")
	applyStringEnv(&cfg.OpenAIAPIKey, "OPENAI_API_KEY")
	applyStringEnv(&cfg.OpenAIModel, "OPENAI_MODEL")
	applyStringEnv(&cfg.SearchLanguage, "SEARCH_LANGUAGE")
	applyStringEnv(&cfg.LogLevel, "LOG_LEVEL")
	applyIntEnv(&cfg.WorkerConcurrency, "WORKER_CONCURRENCY")
	applyDurationEnv(&cfg.WorkerPollInterval, "WORKER_POLL_INTERVAL")
	applyDurationEnv(&cfg.WorkerLockTTL, "WORKER_LOCK_TTL")
	applyIntEnv(&cfg.MaxAttempts, "MAX_ATTEMPTS")
	applyDurationEnv(&cfg.ClientTimeout, "CLIENT_TIMEOUT")
	applyInt64Env(&cfg.MaxUploadBytes, "MAX_UPLOAD_BYTES")
	applyIntEnv(&cfg.ChatContextLimit, "CHAT_CONTEXT_LIMIT")
}

func applyStringEnv(dst *string, key string) {
	if value := os.Getenv(key); value != "" {
		*dst = value
	}
}

func applyIntEnv(dst *int, key string) {
	if value := os.Getenv(key); value != "" {
		if parsed, err := strconv.Atoi(value); err == nil {
			*dst = parsed
		}
	}
}

func applyInt64Env(dst *int64, key string) {
	if value := os.Getenv(key); value != "" {
		if parsed, err := strconv.ParseInt(value, 10, 64); err == nil {
			*dst = parsed
		}
	}
}

func applyDurationEnv(dst *time.Duration, key string) {
	if value := os.Getenv(key); value != "" {
		if parsed, err := time.ParseDuration(value); err == nil {
			*dst = parsed
		}
	}
}
