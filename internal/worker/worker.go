package worker

import (
	"context"
	"errors"
	"fmt"
	"os"
	"sync"
	"time"

	"github.com/sikvel71rus/meeting-helper/internal/config"
	"github.com/sikvel71rus/meeting-helper/internal/llm"
	"github.com/sikvel71rus/meeting-helper/internal/repository"
	"github.com/sikvel71rus/meeting-helper/internal/speech"
	"go.uber.org/zap"
)

type Worker struct {
	store  repository.Store
	speech speech.Client
	llm    llm.Client
	cfg    config.Config
	id     string
	log    *zap.Logger
}

func New(store repository.Store, speechClient speech.Client, llmClient llm.Client, cfg config.Config, log *zap.Logger) *Worker {
	if log == nil {
		log = zap.NewNop()
	}
	return &Worker{
		store:  store,
		speech: speechClient,
		llm:    llmClient,
		cfg:    cfg,
		id:     workerID(),
		log:    log,
	}
}

func (w *Worker) Run(ctx context.Context) error {
	concurrency := w.cfg.WorkerConcurrency
	if concurrency <= 0 {
		concurrency = 1
	}
	poll := w.cfg.WorkerPollInterval
	if poll <= 0 {
		poll = 2 * time.Second
	}

	sem := make(chan struct{}, concurrency)
	var wg sync.WaitGroup
	ticker := time.NewTicker(poll)
	defer ticker.Stop()

	w.log.Info("worker started", zap.String("worker_id", w.id), zap.Int("concurrency", concurrency))
	defer w.log.Info("worker stopped", zap.String("worker_id", w.id))

	for {
		available := concurrency - len(sem)
		if available > 0 {
			jobs, err := w.store.ClaimTasks(ctx, w.id, available, w.cfg.WorkerLockTTL, w.cfg.MaxAttempts)
			if err != nil {
				if ctx.Err() != nil {
					wg.Wait()
					return nil
				}
				w.log.Error("claim tasks failed", zap.Error(err))
			}
			for _, job := range jobs {
				sem <- struct{}{}
				wg.Add(1)
				go func(job repository.TaskJob) {
					defer func() {
						<-sem
						wg.Done()
					}()
					w.Process(ctx, job)
				}(job)
			}
		}

		select {
		case <-ctx.Done():
			wg.Wait()
			return nil
		case <-ticker.C:
		}
	}
}

func (w *Worker) Process(ctx context.Context, job repository.TaskJob) {
	w.log.Info("task processing started", zap.String("task_id", job.Task.ID), zap.String("meeting_id", job.Meeting.ID), zap.Int("attempts", job.Task.Attempts))

	transcript := ""
	if job.Transcript != nil && *job.Transcript != "" {
		transcript = *job.Transcript
	} else {
		text, err := w.transcribe(ctx, job.Meeting.StoredPath)
		if err != nil {
			w.handleProcessError(ctx, job.Task.ID, err)
			return
		}
		transcript = text
		if err := w.store.SaveTranscript(ctx, job.Task.ID, job.Meeting.ID, transcript); err != nil {
			w.handleProcessError(ctx, job.Task.ID, err)
			return
		}
	}

	summary, err := w.summarize(ctx, transcript)
	if err != nil {
		w.handleProcessError(ctx, job.Task.ID, err)
		return
	}
	if err := w.store.SaveSummaryAndComplete(ctx, job.Task.ID, job.Meeting.ID, summary); err != nil {
		w.handleProcessError(ctx, job.Task.ID, err)
		return
	}
	w.log.Info("task processing completed", zap.String("task_id", job.Task.ID), zap.String("meeting_id", job.Meeting.ID))
}

func (w *Worker) transcribe(ctx context.Context, path string) (string, error) {
	callCtx, cancel := timeoutContext(ctx, w.cfg.ClientTimeout)
	defer cancel()
	return w.speech.Transcribe(callCtx, path)
}

func (w *Worker) summarize(ctx context.Context, transcript string) (string, error) {
	callCtx, cancel := timeoutContext(ctx, w.cfg.ClientTimeout)
	defer cancel()
	return w.llm.Summarize(callCtx, transcript)
}

func (w *Worker) handleProcessError(ctx context.Context, taskID string, err error) {
	if errors.Is(err, context.Canceled) && ctx.Err() != nil {
		w.log.Info("task interrupted by shutdown", zap.String("task_id", taskID))
		return
	}
	msg := err.Error()
	if failErr := w.store.FailTask(context.Background(), taskID, msg); failErr != nil {
		w.log.Error("failed to persist task failure", zap.String("task_id", taskID), zap.Error(failErr))
		return
	}
	w.log.Error("task failed", zap.String("task_id", taskID), zap.Error(err))
}

func workerID() string {
	host, _ := os.Hostname()
	return fmt.Sprintf("%s:%d:%d", host, os.Getpid(), time.Now().UnixNano())
}

func timeoutContext(ctx context.Context, timeout time.Duration) (context.Context, context.CancelFunc) {
	if timeout <= 0 {
		return ctx, func() {}
	}
	return context.WithTimeout(ctx, timeout)
}
