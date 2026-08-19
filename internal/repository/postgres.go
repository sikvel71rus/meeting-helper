package repository

import (
	"context"
	"database/sql"
	"embed"
	"errors"
	"fmt"
	"strings"
	"time"

	_ "github.com/jackc/pgx/v5/stdlib"
	"github.com/pressly/goose/v3"
	"github.com/sikvel71rus/meeting-helper/internal/model"
)

//go:embed migrations/*.sql
var migrations embed.FS

type PostgresStore struct {
	db *sql.DB
}

func NewPostgresStore(dsn string) (*PostgresStore, error) {
	db, err := sql.Open("pgx", dsn)
	if err != nil {
		return nil, err
	}
	goose.SetBaseFS(migrations)
	if err := goose.SetDialect("postgres"); err != nil {
		_ = db.Close()
		return nil, err
	}
	if err := goose.Up(db, "migrations"); err != nil {
		_ = db.Close()
		return nil, err
	}
	return &PostgresStore{db: db}, nil
}

func (s *PostgresStore) Close() error {
	return s.db.Close()
}

func (s *PostgresStore) GetOrCreateUser(ctx context.Context, externalID string) (model.User, error) {
	var user model.User
	err := s.db.QueryRowContext(ctx, `
		INSERT INTO users (external_id)
		VALUES ($1)
		ON CONFLICT (external_id) DO UPDATE SET external_id = EXCLUDED.external_id
		RETURNING id::text, external_id, created_at
	`, externalID).Scan(&user.ID, &user.ExternalID, &user.CreatedAt)
	return user, err
}

func (s *PostgresStore) AllocateMeetingID(ctx context.Context) (string, error) {
	var id string
	err := s.db.QueryRowContext(ctx, `SELECT gen_random_uuid()::text`).Scan(&id)
	return id, err
}

func (s *PostgresStore) CreateMeetingWithTask(ctx context.Context, externalUserID, meetingID, originalFilename, storedPath string) (model.Meeting, model.ProcessingTask, error) {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return model.Meeting{}, model.ProcessingTask{}, err
	}
	defer tx.Rollback()

	user, err := getOrCreateUserTx(ctx, tx, externalUserID)
	if err != nil {
		return model.Meeting{}, model.ProcessingTask{}, err
	}

	var meeting model.Meeting
	err = tx.QueryRowContext(ctx, `
		INSERT INTO meetings (id, user_id, original_filename, stored_path)
		VALUES ($1, $2, $3, $4)
		RETURNING id::text, user_id::text, original_filename, stored_path, created_at, updated_at
	`, meetingID, user.ID, originalFilename, storedPath).Scan(
		&meeting.ID,
		&meeting.UserID,
		&meeting.OriginalFilename,
		&meeting.StoredPath,
		&meeting.CreatedAt,
		&meeting.UpdatedAt,
	)
	if err != nil {
		return model.Meeting{}, model.ProcessingTask{}, err
	}

	var task model.ProcessingTask
	err = tx.QueryRowContext(ctx, `
		INSERT INTO processing_tasks (meeting_id, status)
		VALUES ($1, $2)
		RETURNING id::text, meeting_id::text, status, attempts, locked_by, locked_until, last_error, created_at, updated_at, completed_at
	`, meeting.ID, model.StatusCreated).Scan(
		&task.ID,
		&task.MeetingID,
		&task.Status,
		&task.Attempts,
		&task.LockedBy,
		&task.LockedUntil,
		&task.LastError,
		&task.CreatedAt,
		&task.UpdatedAt,
		&task.CompletedAt,
	)
	if err != nil {
		return model.Meeting{}, model.ProcessingTask{}, err
	}

	if err := insertStatusHistory(ctx, tx, task.ID, nil, model.StatusCreated, "task created"); err != nil {
		return model.Meeting{}, model.ProcessingTask{}, err
	}

	if err := tx.Commit(); err != nil {
		return model.Meeting{}, model.ProcessingTask{}, err
	}
	return meeting, task, nil
}

func (s *PostgresStore) ListMeetings(ctx context.Context, externalUserID string) ([]model.MeetingListItem, error) {
	rows, err := s.db.QueryContext(ctx, `
		SELECT m.id::text, t.id::text, m.original_filename, t.status, sm.text, m.created_at, t.updated_at
		FROM meetings m
		JOIN users u ON u.id = m.user_id
		JOIN processing_tasks t ON t.meeting_id = m.id
		LEFT JOIN summaries sm ON sm.meeting_id = m.id
		WHERE u.external_id = $1
		ORDER BY m.created_at DESC
	`, externalUserID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var items []model.MeetingListItem
	for rows.Next() {
		var item model.MeetingListItem
		if err := rows.Scan(&item.MeetingID, &item.TaskID, &item.OriginalFilename, &item.Status, &item.Summary, &item.CreatedAt, &item.UpdatedAt); err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, rows.Err()
}

func (s *PostgresStore) GetMeetingDetails(ctx context.Context, externalUserID, meetingID string) (model.MeetingDetails, error) {
	var details model.MeetingDetails
	err := s.db.QueryRowContext(ctx, `
		SELECT
			m.id::text, m.user_id::text, m.original_filename, m.stored_path, m.created_at, m.updated_at,
			t.id::text, t.meeting_id::text, t.status, t.attempts, t.locked_by, t.locked_until, t.last_error, t.created_at, t.updated_at, t.completed_at,
			tr.text, sm.text
		FROM meetings m
		JOIN users u ON u.id = m.user_id
		JOIN processing_tasks t ON t.meeting_id = m.id
		LEFT JOIN transcripts tr ON tr.meeting_id = m.id
		LEFT JOIN summaries sm ON sm.meeting_id = m.id
		WHERE u.external_id = $1 AND m.id = $2
	`, externalUserID, meetingID).Scan(
		&details.Meeting.ID,
		&details.Meeting.UserID,
		&details.Meeting.OriginalFilename,
		&details.Meeting.StoredPath,
		&details.Meeting.CreatedAt,
		&details.Meeting.UpdatedAt,
		&details.Task.ID,
		&details.Task.MeetingID,
		&details.Task.Status,
		&details.Task.Attempts,
		&details.Task.LockedBy,
		&details.Task.LockedUntil,
		&details.Task.LastError,
		&details.Task.CreatedAt,
		&details.Task.UpdatedAt,
		&details.Task.CompletedAt,
		&details.Transcript,
		&details.Summary,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return model.MeetingDetails{}, ErrNotFound
	}
	return details, err
}

func (s *PostgresStore) Search(ctx context.Context, externalUserID, query, language string, limit int) ([]model.SearchResult, error) {
	rows, err := s.db.QueryContext(ctx, `
		WITH docs AS (
			SELECT
				m.id,
				m.original_filename,
				t.status,
				m.created_at,
				concat_ws(' ', tr.text, sm.text) AS body
			FROM meetings m
			JOIN users u ON u.id = m.user_id
			JOIN processing_tasks t ON t.meeting_id = m.id
			LEFT JOIN transcripts tr ON tr.meeting_id = m.id
			LEFT JOIN summaries sm ON sm.meeting_id = m.id
			WHERE u.external_id = $1 AND (tr.text IS NOT NULL OR sm.text IS NOT NULL)
		),
		q AS (SELECT plainto_tsquery($2::regconfig, $3) AS query)
		SELECT id::text, original_filename, status, ts_headline($2::regconfig, body, q.query, 'StartSel=,StopSel=,MaxWords=24,MinWords=8'), ts_rank_cd(to_tsvector($2::regconfig, body), q.query), created_at
		FROM docs, q
		WHERE to_tsvector($2::regconfig, body) @@ q.query
		ORDER BY 5 DESC, created_at DESC
		LIMIT $4
	`, externalUserID, validSearchLanguage(language), query, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var results []model.SearchResult
	for rows.Next() {
		var item model.SearchResult
		if err := rows.Scan(&item.MeetingID, &item.OriginalFilename, &item.Status, &item.Snippet, &item.Rank, &item.CreatedAt); err != nil {
			return nil, err
		}
		results = append(results, item)
	}
	return results, rows.Err()
}

func (s *PostgresStore) GetMeetingContext(ctx context.Context, externalUserID, meetingID string) (model.MeetingContext, error) {
	var c model.MeetingContext
	err := s.db.QueryRowContext(ctx, `
		SELECT m.id::text, COALESCE(tr.text, ''), COALESCE(sm.text, '')
		FROM meetings m
		JOIN users u ON u.id = m.user_id
		LEFT JOIN transcripts tr ON tr.meeting_id = m.id
		LEFT JOIN summaries sm ON sm.meeting_id = m.id
		WHERE u.external_id = $1 AND m.id = $2
	`, externalUserID, meetingID).Scan(&c.MeetingID, &c.Transcript, &c.Summary)
	if errors.Is(err, sql.ErrNoRows) {
		return model.MeetingContext{}, ErrNotFound
	}
	return c, err
}

func (s *PostgresStore) GetTopMeetingContexts(ctx context.Context, externalUserID, query, language string, limit int) ([]model.MeetingContext, error) {
	rows, err := s.db.QueryContext(ctx, `
		WITH docs AS (
			SELECT m.id, COALESCE(tr.text, '') AS transcript, COALESCE(sm.text, '') AS summary, concat_ws(' ', tr.text, sm.text) AS body
			FROM meetings m
			JOIN users u ON u.id = m.user_id
			LEFT JOIN transcripts tr ON tr.meeting_id = m.id
			LEFT JOIN summaries sm ON sm.meeting_id = m.id
			WHERE u.external_id = $1 AND (tr.text IS NOT NULL OR sm.text IS NOT NULL)
		),
		q AS (SELECT plainto_tsquery($2::regconfig, $3) AS query)
		SELECT id::text, transcript, summary
		FROM docs, q
		WHERE to_tsvector($2::regconfig, body) @@ q.query
		ORDER BY ts_rank_cd(to_tsvector($2::regconfig, body), q.query) DESC
		LIMIT $4
	`, externalUserID, validSearchLanguage(language), query, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var contexts []model.MeetingContext
	for rows.Next() {
		var item model.MeetingContext
		if err := rows.Scan(&item.MeetingID, &item.Transcript, &item.Summary); err != nil {
			return nil, err
		}
		contexts = append(contexts, item)
	}
	return contexts, rows.Err()
}

func (s *PostgresStore) SaveChatMessage(ctx context.Context, externalUserID string, meetingID *string, question, answer string, contextIDs []string) (model.ChatMessage, error) {
	user, err := s.GetOrCreateUser(ctx, externalUserID)
	if err != nil {
		return model.ChatMessage{}, err
	}
	var msg model.ChatMessage
	err = s.db.QueryRowContext(ctx, `
		INSERT INTO chat_messages (user_id, meeting_id, question, answer, context_meeting_ids)
		VALUES ($1, $2, $3, $4, $5)
		RETURNING id::text, user_id::text, meeting_id::text, question, answer, created_at
	`, user.ID, nullableString(meetingID), question, answer, pgTextArray(contextIDs)).Scan(
		&msg.ID,
		&msg.UserID,
		&msg.MeetingID,
		&msg.Question,
		&msg.Answer,
		&msg.CreatedAt,
	)
	msg.ContextMeetingIDs = contextIDs
	return msg, err
}

func (s *PostgresStore) Health(ctx context.Context) (model.Health, error) {
	if err := s.db.PingContext(ctx); err != nil {
		return model.Health{DatabaseOK: false}, err
	}
	rows, err := s.db.QueryContext(ctx, `SELECT status, COUNT(*) FROM processing_tasks GROUP BY status`)
	if err != nil {
		return model.Health{DatabaseOK: true}, err
	}
	defer rows.Close()
	health := model.Health{DatabaseOK: true, Tasks: map[string]int{}}
	for rows.Next() {
		var status string
		var count int
		if err := rows.Scan(&status, &count); err != nil {
			return model.Health{}, err
		}
		health.Tasks[status] = count
	}
	return health, rows.Err()
}

func (s *PostgresStore) ClaimTasks(ctx context.Context, workerID string, limit int, lockTTL time.Duration, maxAttempts int) ([]TaskJob, error) {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()

	rows, err := tx.QueryContext(ctx, `
		WITH claimed AS (
			SELECT t.*
			FROM processing_tasks t
			WHERE (t.status = $1 OR (t.status = $2 AND t.locked_until < now()))
			  AND t.attempts < $3
			ORDER BY t.created_at
			LIMIT $4
			FOR UPDATE OF t SKIP LOCKED
		)
		SELECT
			t.id::text, t.meeting_id::text, t.status, t.attempts, t.locked_by, t.locked_until, t.last_error, t.created_at, t.updated_at, t.completed_at,
			m.id::text, m.user_id::text, m.original_filename, m.stored_path, m.created_at, m.updated_at,
			tr.text
		FROM claimed t
		JOIN meetings m ON m.id = t.meeting_id
		LEFT JOIN transcripts tr ON tr.meeting_id = m.id
		ORDER BY t.created_at
	`, model.StatusCreated, model.StatusProcessing, maxAttempts, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	jobs := make([]TaskJob, 0, limit)
	for rows.Next() {
		var job TaskJob
		if err := rows.Scan(
			&job.Task.ID,
			&job.Task.MeetingID,
			&job.Task.Status,
			&job.Task.Attempts,
			&job.Task.LockedBy,
			&job.Task.LockedUntil,
			&job.Task.LastError,
			&job.Task.CreatedAt,
			&job.Task.UpdatedAt,
			&job.Task.CompletedAt,
			&job.Meeting.ID,
			&job.Meeting.UserID,
			&job.Meeting.OriginalFilename,
			&job.Meeting.StoredPath,
			&job.Meeting.CreatedAt,
			&job.Meeting.UpdatedAt,
			&job.Transcript,
		); err != nil {
			return nil, err
		}
		jobs = append(jobs, job)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	for i := range jobs {
		prev := jobs[i].Task.Status
		err := tx.QueryRowContext(ctx, `
			UPDATE processing_tasks
			SET status = $1,
			    attempts = attempts + 1,
			    locked_by = $2,
			    locked_until = now() + $3::interval,
			    updated_at = now(),
			    last_error = NULL
			WHERE id = $4
			RETURNING status, attempts, locked_by, locked_until, last_error, updated_at
		`, model.StatusProcessing, workerID, intervalLiteral(lockTTL), jobs[i].Task.ID).Scan(
			&jobs[i].Task.Status,
			&jobs[i].Task.Attempts,
			&jobs[i].Task.LockedBy,
			&jobs[i].Task.LockedUntil,
			&jobs[i].Task.LastError,
			&jobs[i].Task.UpdatedAt,
		)
		if err != nil {
			return nil, err
		}
		if err := insertStatusHistory(ctx, tx, jobs[i].Task.ID, &prev, model.StatusProcessing, "task claimed by worker"); err != nil {
			return nil, err
		}
	}

	if err := tx.Commit(); err != nil {
		return nil, err
	}
	return jobs, nil
}

func (s *PostgresStore) SaveTranscript(ctx context.Context, taskID, meetingID, transcript string) error {
	return s.transitionWithTx(ctx, taskID, func(tx *sql.Tx, prev model.TaskStatus) (model.TaskStatus, string, error) {
		_, err := tx.ExecContext(ctx, `
			INSERT INTO transcripts (meeting_id, text)
			VALUES ($1, $2)
			ON CONFLICT (meeting_id) DO UPDATE SET text = EXCLUDED.text, created_at = now()
		`, meetingID, transcript)
		if err != nil {
			return "", "", err
		}
		return model.StatusTranscribed, "transcription saved", nil
	})
}

func (s *PostgresStore) SaveSummaryAndComplete(ctx context.Context, taskID, meetingID, summary string) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	prev, err := getTaskStatusForUpdate(ctx, tx, taskID)
	if err != nil {
		return err
	}
	_, err = tx.ExecContext(ctx, `
		INSERT INTO summaries (meeting_id, text)
		VALUES ($1, $2)
		ON CONFLICT (meeting_id) DO UPDATE SET text = EXCLUDED.text, created_at = now()
	`, meetingID, summary)
	if err != nil {
		return err
	}
	if err := updateTaskStatusTx(ctx, tx, taskID, model.StatusSummarized, nil, true); err != nil {
		return err
	}
	if err := insertStatusHistory(ctx, tx, taskID, &prev, model.StatusSummarized, "summary saved"); err != nil {
		return err
	}
	completedPrev := model.StatusSummarized
	if err := updateTaskStatusTx(ctx, tx, taskID, model.StatusCompleted, nil, true); err != nil {
		return err
	}
	if err := insertStatusHistory(ctx, tx, taskID, &completedPrev, model.StatusCompleted, "task completed"); err != nil {
		return err
	}
	_, err = tx.ExecContext(ctx, `UPDATE meetings SET updated_at = now() WHERE id = $1`, meetingID)
	if err != nil {
		return err
	}
	return tx.Commit()
}

func (s *PostgresStore) FailTask(ctx context.Context, taskID string, errMessage string) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	prev, err := getTaskStatusForUpdate(ctx, tx, taskID)
	if err != nil {
		return err
	}
	if err := updateTaskStatusTx(ctx, tx, taskID, model.StatusFailed, &errMessage, true); err != nil {
		return err
	}
	if err := insertStatusHistory(ctx, tx, taskID, &prev, model.StatusFailed, errMessage); err != nil {
		return err
	}
	return tx.Commit()
}

func (s *PostgresStore) RetryTask(ctx context.Context, externalUserID, meetingID string) (model.ProcessingTask, error) {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return model.ProcessingTask{}, err
	}
	defer tx.Rollback()

	var task model.ProcessingTask
	err = tx.QueryRowContext(ctx, `
		SELECT t.id::text, t.meeting_id::text, t.status, t.attempts, t.locked_by, t.locked_until, t.last_error, t.created_at, t.updated_at, t.completed_at
		FROM processing_tasks t
		JOIN meetings m ON m.id = t.meeting_id
		JOIN users u ON u.id = m.user_id
		WHERE u.external_id = $1 AND m.id = $2
		FOR UPDATE OF t
	`, externalUserID, meetingID).Scan(
		&task.ID,
		&task.MeetingID,
		&task.Status,
		&task.Attempts,
		&task.LockedBy,
		&task.LockedUntil,
		&task.LastError,
		&task.CreatedAt,
		&task.UpdatedAt,
		&task.CompletedAt,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return model.ProcessingTask{}, ErrNotFound
	}
	if err != nil {
		return model.ProcessingTask{}, err
	}
	if task.Status != model.StatusFailed {
		return model.ProcessingTask{}, ErrInvalidStatus
	}

	prev := task.Status
	err = tx.QueryRowContext(ctx, `
		UPDATE processing_tasks
		SET status = $1, attempts = 0, locked_by = NULL, locked_until = NULL, last_error = NULL, completed_at = NULL, updated_at = now()
		WHERE id = $2
		RETURNING status, attempts, locked_by, locked_until, last_error, updated_at, completed_at
	`, model.StatusCreated, task.ID).Scan(
		&task.Status,
		&task.Attempts,
		&task.LockedBy,
		&task.LockedUntil,
		&task.LastError,
		&task.UpdatedAt,
		&task.CompletedAt,
	)
	if err != nil {
		return model.ProcessingTask{}, err
	}
	if err := insertStatusHistory(ctx, tx, task.ID, &prev, model.StatusCreated, "manual retry requested"); err != nil {
		return model.ProcessingTask{}, err
	}
	return task, tx.Commit()
}

func (s *PostgresStore) transitionWithTx(ctx context.Context, taskID string, fn func(*sql.Tx, model.TaskStatus) (model.TaskStatus, string, error)) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	prev, err := getTaskStatusForUpdate(ctx, tx, taskID)
	if err != nil {
		return err
	}
	next, msg, err := fn(tx, prev)
	if err != nil {
		return err
	}
	if err := updateTaskStatusTx(ctx, tx, taskID, next, nil, false); err != nil {
		return err
	}
	if err := insertStatusHistory(ctx, tx, taskID, &prev, next, msg); err != nil {
		return err
	}
	return tx.Commit()
}

func getOrCreateUserTx(ctx context.Context, tx *sql.Tx, externalID string) (model.User, error) {
	var user model.User
	err := tx.QueryRowContext(ctx, `
		INSERT INTO users (external_id)
		VALUES ($1)
		ON CONFLICT (external_id) DO UPDATE SET external_id = EXCLUDED.external_id
		RETURNING id::text, external_id, created_at
	`, externalID).Scan(&user.ID, &user.ExternalID, &user.CreatedAt)
	return user, err
}

func getTaskStatusForUpdate(ctx context.Context, tx *sql.Tx, taskID string) (model.TaskStatus, error) {
	var status model.TaskStatus
	err := tx.QueryRowContext(ctx, `SELECT status FROM processing_tasks WHERE id = $1 FOR UPDATE`, taskID).Scan(&status)
	if errors.Is(err, sql.ErrNoRows) {
		return "", ErrNotFound
	}
	return status, err
}

func updateTaskStatusTx(ctx context.Context, tx *sql.Tx, taskID string, status model.TaskStatus, lastError *string, terminal bool) error {
	completedExpr := "completed_at"
	if terminal {
		completedExpr = "now()"
	}
	_, err := tx.ExecContext(ctx, fmt.Sprintf(`
		UPDATE processing_tasks
		SET status = $1, last_error = $2, locked_by = NULL, locked_until = NULL, updated_at = now(), completed_at = %s
		WHERE id = $3
	`, completedExpr), status, lastError, taskID)
	return err
}

func insertStatusHistory(ctx context.Context, tx *sql.Tx, taskID string, from *model.TaskStatus, to model.TaskStatus, message string) error {
	_, err := tx.ExecContext(ctx, `
		INSERT INTO status_history (task_id, from_status, to_status, message)
		VALUES ($1, $2, $3, $4)
	`, taskID, from, to, message)
	return err
}

func validSearchLanguage(language string) string {
	switch strings.ToLower(strings.TrimSpace(language)) {
	case "russian", "english", "simple":
		return strings.ToLower(strings.TrimSpace(language))
	default:
		return "russian"
	}
}

func intervalLiteral(d time.Duration) string {
	if d <= 0 {
		d = 10 * time.Minute
	}
	return fmt.Sprintf("%f seconds", d.Seconds())
}

func nullableString(value *string) any {
	if value == nil || *value == "" {
		return nil
	}
	return *value
}

func pgTextArray(values []string) string {
	if len(values) == 0 {
		return "{}"
	}
	escaped := make([]string, 0, len(values))
	for _, value := range values {
		value = strings.ReplaceAll(value, `\`, `\\`)
		value = strings.ReplaceAll(value, `"`, `\"`)
		escaped = append(escaped, `"`+value+`"`)
	}
	return "{" + strings.Join(escaped, ",") + "}"
}
