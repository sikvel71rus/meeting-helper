package service

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/sikvel71rus/meeting-helper/internal/config"
	"github.com/sikvel71rus/meeting-helper/internal/llm"
	"github.com/sikvel71rus/meeting-helper/internal/model"
	"github.com/sikvel71rus/meeting-helper/internal/repository"
	"go.uber.org/zap"
)

type MeetingService struct {
	store  repository.Store
	llm    llm.Client
	cfg    config.Config
	logger *zap.Logger
}

func NewMeetingService(store repository.Store, llmClient llm.Client, cfg config.Config, logger *zap.Logger) *MeetingService {
	if logger == nil {
		logger = zap.NewNop()
	}
	return &MeetingService{store: store, llm: llmClient, cfg: cfg, logger: logger}
}

func (s *MeetingService) Start(ctx context.Context, externalUserID string) (model.User, error) {
	if strings.TrimSpace(externalUserID) == "" {
		return model.User{}, ErrInvalidUser
	}
	user, err := s.store.GetOrCreateUser(ctx, externalUserID)
	if err != nil {
		return model.User{}, err
	}
	s.logger.Info("user registered", zap.String("user_external_id", externalUserID))
	return user, nil
}

func (s *MeetingService) Load(ctx context.Context, externalUserID, sourcePath string) (LoadResult, error) {
	if strings.TrimSpace(externalUserID) == "" {
		return LoadResult{}, ErrInvalidUser
	}
	ext := strings.ToLower(filepath.Ext(sourcePath))
	if !supportedExt(ext) {
		return LoadResult{}, fmt.Errorf("%w: %s", ErrUnsupportedFile, ext)
	}
	info, err := os.Stat(sourcePath)
	if err != nil {
		return LoadResult{}, err
	}
	if info.Size() > s.cfg.MaxUploadBytes {
		return LoadResult{}, ErrFileTooLarge
	}

	meetingID, err := s.store.AllocateMeetingID(ctx)
	if err != nil {
		return LoadResult{}, err
	}
	storedPath := filepath.Join(s.cfg.StorageDir, "uploads", sanitizePathPart(externalUserID), meetingID+ext)
	if err := copyFile(sourcePath, storedPath); err != nil {
		return LoadResult{}, err
	}
	meeting, task, err := s.store.CreateMeetingWithTask(ctx, externalUserID, meetingID, filepath.Base(sourcePath), storedPath)
	if err != nil {
		_ = os.Remove(storedPath)
		return LoadResult{}, err
	}
	s.logger.Info("meeting loaded",
		zap.String("meeting_id", meeting.ID),
		zap.String("task_id", task.ID),
		zap.String("user_external_id", externalUserID),
		zap.Int64("file_size", info.Size()),
	)
	return LoadResult{Meeting: meeting, Task: task}, nil
}

func (s *MeetingService) List(ctx context.Context, externalUserID string) ([]model.MeetingListItem, error) {
	if strings.TrimSpace(externalUserID) == "" {
		return nil, ErrInvalidUser
	}
	return s.store.ListMeetings(ctx, externalUserID)
}

func (s *MeetingService) Status(ctx context.Context, externalUserID, meetingID string) (model.MeetingDetails, error) {
	return s.Get(ctx, externalUserID, meetingID)
}

func (s *MeetingService) Get(ctx context.Context, externalUserID, meetingID string) (model.MeetingDetails, error) {
	if strings.TrimSpace(externalUserID) == "" {
		return model.MeetingDetails{}, ErrInvalidUser
	}
	details, err := s.store.GetMeetingDetails(ctx, externalUserID, meetingID)
	if errors.Is(err, repository.ErrNotFound) {
		return model.MeetingDetails{}, repository.ErrNotFound
	}
	return details, err
}

func (s *MeetingService) Find(ctx context.Context, externalUserID, query string, limit int) ([]model.SearchResult, error) {
	if strings.TrimSpace(externalUserID) == "" {
		return nil, ErrInvalidUser
	}
	if limit <= 0 {
		limit = s.cfg.ChatContextLimit
	}
	return s.store.Search(ctx, externalUserID, query, s.cfg.SearchLanguage, limit)
}

func (s *MeetingService) Chat(ctx context.Context, externalUserID string, meetingID *string, question string) (ChatResult, error) {
	if strings.TrimSpace(externalUserID) == "" {
		return ChatResult{}, ErrInvalidUser
	}
	var contexts []model.MeetingContext
	var err error
	if meetingID != nil && strings.TrimSpace(*meetingID) != "" {
		c, err := s.store.GetMeetingContext(ctx, externalUserID, *meetingID)
		if err != nil {
			if errors.Is(err, repository.ErrNotFound) {
				return ChatResult{}, repository.ErrNotFound
			}
			return ChatResult{}, err
		}
		contexts = []model.MeetingContext{c}
	} else {
		contexts, err = s.store.GetTopMeetingContexts(ctx, externalUserID, question, s.cfg.SearchLanguage, s.cfg.ChatContextLimit)
		if err != nil {
			return ChatResult{}, err
		}
	}
	if len(contexts) == 0 {
		return ChatResult{}, ErrNoContext
	}

	answerCtx := ctx
	cancel := func() {}
	if s.cfg.ClientTimeout > 0 {
		answerCtx, cancel = context.WithTimeout(ctx, s.cfg.ClientTimeout)
	}
	defer cancel()
	answer, err := s.llm.Answer(answerCtx, question, contexts)
	if err != nil {
		return ChatResult{}, fmt.Errorf("%w: %v", ErrClientUnavailable, err)
	}
	contextIDs := make([]string, 0, len(contexts))
	for _, c := range contexts {
		contextIDs = append(contextIDs, c.MeetingID)
	}
	if _, err := s.store.SaveChatMessage(ctx, externalUserID, meetingID, question, answer, contextIDs); err != nil {
		return ChatResult{}, err
	}
	return ChatResult{Answer: answer, MeetingID: meetingID, ContextMeetingIDs: contextIDs}, nil
}

func (s *MeetingService) Retry(ctx context.Context, externalUserID, meetingID string) (model.ProcessingTask, error) {
	if strings.TrimSpace(externalUserID) == "" {
		return model.ProcessingTask{}, ErrInvalidUser
	}
	return s.store.RetryTask(ctx, externalUserID, meetingID)
}

func (s *MeetingService) Health(ctx context.Context) (model.Health, error) {
	return s.store.Health(ctx)
}

func supportedExt(ext string) bool {
	switch ext {
	case ".txt", ".md", ".wav", ".mp3", ".m4a", ".ogg":
		return true
	default:
		return false
	}
}

func copyFile(src, dst string) error {
	if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
		return err
	}
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()
	out, err := os.Create(dst)
	if err != nil {
		return err
	}
	defer out.Close()
	if _, err := io.Copy(out, in); err != nil {
		return err
	}
	return out.Sync()
}

func sanitizePathPart(value string) string {
	value = strings.TrimSpace(value)
	value = strings.ReplaceAll(value, string(os.PathSeparator), "_")
	value = strings.ReplaceAll(value, "..", "_")
	if value == "" {
		return "unknown"
	}
	return value
}
