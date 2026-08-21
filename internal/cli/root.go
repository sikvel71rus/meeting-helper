package cli

import (
	"context"
	"fmt"
	"os/signal"
	"syscall"
	"time"

	"github.com/sikvel71rus/meeting-helper/internal/config"
	"github.com/sikvel71rus/meeting-helper/internal/service"
	"github.com/spf13/cobra"
)

func NewRoot(cfg config.Config) *cobra.Command {
	root := &cobra.Command{
		Use:           "meeting-helper",
		Short:         "Smart helper for meeting transcripts",
		SilenceUsage:  true,
		SilenceErrors: true,
	}

	root.AddCommand(
		newStartCommand(cfg),
		newLoadCommand(cfg),
		newListCommand(cfg),
		newStatusCommand(cfg),
		newGetCommand(cfg),
		newFindCommand(cfg),
		newChatCommand(cfg),
		newRetryCommand(cfg),
		newHealthCommand(cfg),
		newWorkerCommand(cfg),
	)
	return root
}

func commandContext(timeout time.Duration) (context.Context, context.CancelFunc) {
	if timeout <= 0 {
		return context.Background(), func() {}
	}
	return context.WithTimeout(context.Background(), timeout)
}

func signalContext() (context.Context, context.CancelFunc) {
	return signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM, syscall.SIGQUIT)
}

func requireUser(cfg config.Config) (string, error) {
	if cfg.UserID == "" {
		return "", fmt.Errorf("%w", service.ErrInvalidUser)
	}
	return cfg.UserID, nil
}
