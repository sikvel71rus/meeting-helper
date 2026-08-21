package cli

import (
	"strings"

	"github.com/sikvel71rus/meeting-helper/internal/config"
	"github.com/spf13/cobra"
)

func newStartCommand(cfg config.Config) *cobra.Command {
	return &cobra.Command{
		Use:   "start",
		Short: "Register current user",
		RunE: func(cmd *cobra.Command, args []string) error {
			userID, err := requireUser(cfg)
			if err != nil {
				return err
			}
			svc, store, err := newService(cfg)
			if err != nil {
				return err
			}
			defer store.Close()
			ctx, cancel := commandContext(cfg.ClientTimeout)
			defer cancel()
			user, err := svc.Start(ctx, userID)
			if err != nil {
				return err
			}
			if cfg.JSONOutput {
				return printJSON(cmd.OutOrStdout(), user)
			}
			line(cmd.OutOrStdout(), "user: %s", user.ExternalID)
			line(cmd.OutOrStdout(), "id: %s", user.ID)
			return nil
		},
	}
}

func newLoadCommand(cfg config.Config) *cobra.Command {
	return &cobra.Command{
		Use:   "load <path>",
		Short: "Load a meeting file and create a processing task",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			userID, err := requireUser(cfg)
			if err != nil {
				return err
			}
			svc, store, err := newService(cfg)
			if err != nil {
				return err
			}
			defer store.Close()
			ctx, cancel := commandContext(cfg.ClientTimeout)
			defer cancel()
			result, err := svc.Load(ctx, userID, args[0])
			if err != nil {
				return err
			}
			if cfg.JSONOutput {
				return printJSON(cmd.OutOrStdout(), result)
			}
			line(cmd.OutOrStdout(), "meeting_id: %s", result.Meeting.ID)
			line(cmd.OutOrStdout(), "task_id: %s", result.Task.ID)
			line(cmd.OutOrStdout(), "status: %s", result.Task.Status)
			line(cmd.OutOrStdout(), "stored_path: %s", result.Meeting.StoredPath)
			line(cmd.OutOrStdout(), "run worker and check status with: meeting-helper --user-id %s status %s", userID, result.Meeting.ID)
			return nil
		},
	}
}

func newListCommand(cfg config.Config) *cobra.Command {
	return &cobra.Command{
		Use:   "list",
		Short: "List meetings for current user",
		RunE: func(cmd *cobra.Command, args []string) error {
			userID, err := requireUser(cfg)
			if err != nil {
				return err
			}
			svc, store, err := newService(cfg)
			if err != nil {
				return err
			}
			defer store.Close()
			ctx, cancel := commandContext(cfg.ClientTimeout)
			defer cancel()
			items, err := svc.List(ctx, userID)
			if err != nil {
				return err
			}
			if cfg.JSONOutput {
				return printJSON(cmd.OutOrStdout(), map[string]any{"items": items})
			}
			for _, item := range items {
				summary := ""
				if item.Summary != nil {
					summary = truncate(*item.Summary, 80)
				}
				line(cmd.OutOrStdout(), "%s  %s  %s  %s", item.MeetingID, item.Status, fmtTime(item.CreatedAt), summary)
			}
			return nil
		},
	}
}

func newStatusCommand(cfg config.Config) *cobra.Command {
	return &cobra.Command{
		Use:   "status <meeting_id>",
		Short: "Show meeting processing status",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			userID, err := requireUser(cfg)
			if err != nil {
				return err
			}
			svc, store, err := newService(cfg)
			if err != nil {
				return err
			}
			defer store.Close()
			ctx, cancel := commandContext(cfg.ClientTimeout)
			defer cancel()
			details, err := svc.Status(ctx, userID, args[0])
			if err != nil {
				return err
			}
			if cfg.JSONOutput {
				return printJSON(cmd.OutOrStdout(), details)
			}
			line(cmd.OutOrStdout(), "meeting_id: %s", details.Meeting.ID)
			line(cmd.OutOrStdout(), "task_id: %s", details.Task.ID)
			line(cmd.OutOrStdout(), "status: %s", details.Task.Status)
			line(cmd.OutOrStdout(), "created_at: %s", fmtTime(details.Meeting.CreatedAt))
			line(cmd.OutOrStdout(), "updated_at: %s", fmtTime(details.Task.UpdatedAt))
			if details.Task.LastError != nil {
				line(cmd.OutOrStdout(), "error: %s", *details.Task.LastError)
			}
			return nil
		},
	}
}

func newGetCommand(cfg config.Config) *cobra.Command {
	return &cobra.Command{
		Use:   "get <meeting_id>",
		Short: "Print meeting transcript",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			userID, err := requireUser(cfg)
			if err != nil {
				return err
			}
			svc, store, err := newService(cfg)
			if err != nil {
				return err
			}
			defer store.Close()
			ctx, cancel := commandContext(cfg.ClientTimeout)
			defer cancel()
			details, err := svc.Get(ctx, userID, args[0])
			if err != nil {
				return err
			}
			if cfg.JSONOutput {
				return printJSON(cmd.OutOrStdout(), details)
			}
			if details.Transcript == nil || *details.Transcript == "" {
				line(cmd.OutOrStdout(), "transcript is not ready")
				return nil
			}
			line(cmd.OutOrStdout(), "%s", *details.Transcript)
			return nil
		},
	}
}

func newFindCommand(cfg config.Config) *cobra.Command {
	var limit int
	c := &cobra.Command{
		Use:   "find <keyword>",
		Short: "Search meetings",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			userID, err := requireUser(cfg)
			if err != nil {
				return err
			}
			svc, store, err := newService(cfg)
			if err != nil {
				return err
			}
			defer store.Close()
			ctx, cancel := commandContext(cfg.ClientTimeout)
			defer cancel()
			results, err := svc.Find(ctx, userID, args[0], limit)
			if err != nil {
				return err
			}
			if cfg.JSONOutput {
				return printJSON(cmd.OutOrStdout(), map[string]any{"items": results})
			}
			for _, item := range results {
				line(cmd.OutOrStdout(), "%s  %s  %s", item.MeetingID, item.Status, item.Snippet)
			}
			return nil
		},
	}
	c.Flags().IntVar(&limit, "limit", 10, "search result limit")
	return c
}

func newChatCommand(cfg config.Config) *cobra.Command {
	var meetingID string
	c := &cobra.Command{
		Use:   "chat <question>",
		Short: "Ask a question about meeting materials",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			userID, err := requireUser(cfg)
			if err != nil {
				return err
			}
			svc, store, err := newService(cfg)
			if err != nil {
				return err
			}
			defer store.Close()
			ctx, cancel := commandContext(cfg.ClientTimeout)
			defer cancel()
			var meetingIDPtr *string
			if strings.TrimSpace(meetingID) != "" {
				meetingIDPtr = &meetingID
			}
			result, err := svc.Chat(ctx, userID, meetingIDPtr, args[0])
			if err != nil {
				return err
			}
			if cfg.JSONOutput {
				return printJSON(cmd.OutOrStdout(), result)
			}
			line(cmd.OutOrStdout(), "%s", result.Answer)
			return nil
		},
	}
	c.Flags().StringVar(&meetingID, "meeting-id", "", "meeting id")
	return c
}

func newRetryCommand(cfg config.Config) *cobra.Command {
	return &cobra.Command{
		Use:   "retry <meeting_id>",
		Short: "Retry failed processing task",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			userID, err := requireUser(cfg)
			if err != nil {
				return err
			}
			svc, store, err := newService(cfg)
			if err != nil {
				return err
			}
			defer store.Close()
			ctx, cancel := commandContext(cfg.ClientTimeout)
			defer cancel()
			task, err := svc.Retry(ctx, userID, args[0])
			if err != nil {
				return err
			}
			if cfg.JSONOutput {
				return printJSON(cmd.OutOrStdout(), task)
			}
			line(cmd.OutOrStdout(), "meeting_id: %s", task.MeetingID)
			line(cmd.OutOrStdout(), "task_id: %s", task.ID)
			line(cmd.OutOrStdout(), "status: %s", task.Status)
			line(cmd.OutOrStdout(), "attempts: %d", task.Attempts)
			return nil
		},
	}
}

func newHealthCommand(cfg config.Config) *cobra.Command {
	return &cobra.Command{
		Use:   "health",
		Short: "Check database and task counters",
		RunE: func(cmd *cobra.Command, args []string) error {
			svc, store, err := newService(cfg)
			if err != nil {
				return err
			}
			defer store.Close()
			ctx, cancel := commandContext(cfg.ClientTimeout)
			defer cancel()
			health, err := svc.Health(ctx)
			if err != nil {
				return err
			}
			if cfg.JSONOutput {
				return printJSON(cmd.OutOrStdout(), health)
			}
			line(cmd.OutOrStdout(), "database_ok: %t", health.DatabaseOK)
			for status, count := range health.Tasks {
				line(cmd.OutOrStdout(), "%s: %d", status, count)
			}
			return nil
		},
	}
}

func newWorkerCommand(cfg config.Config) *cobra.Command {
	return &cobra.Command{
		Use:   "worker",
		Short: "Run background task worker",
		RunE: func(cmd *cobra.Command, args []string) error {
			w, store, err := newWorker(cfg)
			if err != nil {
				return err
			}
			defer store.Close()
			ctx, cancel := signalContext()
			defer cancel()
			return w.Run(ctx)
		},
	}
}

func truncate(value string, limit int) string {
	value = strings.Join(strings.Fields(value), " ")
	if len(value) <= limit {
		return value
	}
	return value[:limit] + "..."
}
