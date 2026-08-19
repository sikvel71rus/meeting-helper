package cli

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"strings"
	"time"

	"github.com/sikvel71rus/meeting-helper/internal/repository"
	"github.com/sikvel71rus/meeting-helper/internal/service"
)

func printJSON(w io.Writer, v any) error {
	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	return enc.Encode(v)
}

func fmtTime(t time.Time) string {
	if t.IsZero() {
		return ""
	}
	return t.Format(time.RFC3339)
}

func UserMessage(err error) string {
	switch {
	case errors.Is(err, repository.ErrNotFound):
		return "meeting not found"
	case errors.Is(err, repository.ErrInvalidStatus):
		return "meeting cannot be retried in its current status"
	case errors.Is(err, service.ErrInvalidUser):
		return "user id is required; pass --user-id or set MEETING_USER_ID"
	case errors.Is(err, service.ErrUnsupportedFile):
		return "unsupported file type"
	case errors.Is(err, service.ErrFileTooLarge):
		return "file is too large"
	case errors.Is(err, service.ErrNoContext):
		return "no meeting context found"
	default:
		msg := strings.TrimSpace(err.Error())
		if msg == "" {
			return "unexpected error"
		}
		return msg
	}
}

func ExitCode(err error) int {
	if errors.Is(err, repository.ErrNotFound) {
		return 4
	}
	if errors.Is(err, service.ErrInvalidUser) || errors.Is(err, service.ErrUnsupportedFile) || errors.Is(err, service.ErrFileTooLarge) {
		return 2
	}
	return 1
}

func line(w io.Writer, format string, args ...any) {
	fmt.Fprintf(w, format+"\n", args...)
}
