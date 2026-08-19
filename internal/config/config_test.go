package config

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"
	"time"
)

func TestParsePrecedence(t *testing.T) {
	t.Setenv("MEETING_USER_ID", "env-user")
	t.Setenv("WORKER_CONCURRENCY", "7")

	dir := t.TempDir()
	path := filepath.Join(dir, "config.json")
	err := os.WriteFile(path, []byte(`{
		"meeting_user_id": "file-user",
		"storage_dir": "/tmp/from-file",
		"worker_concurrency": 3,
		"client_timeout": "5s"
	}`), 0o644)
	if err != nil {
		t.Fatal(err)
	}

	cfg, args, err := Parse([]string{"--config", path, "--storage-dir", "/tmp/from-flag", "list"})
	if err != nil {
		t.Fatal(err)
	}

	if !reflect.DeepEqual([]string{"list"}, args) {
		t.Fatalf("args = %#v", args)
	}
	if cfg.UserID != "env-user" {
		t.Fatalf("UserID = %q", cfg.UserID)
	}
	if cfg.StorageDir != "/tmp/from-flag" {
		t.Fatalf("StorageDir = %q", cfg.StorageDir)
	}
	if cfg.WorkerConcurrency != 7 {
		t.Fatalf("WorkerConcurrency = %d", cfg.WorkerConcurrency)
	}
	if cfg.ClientTimeout != 5*time.Second {
		t.Fatalf("ClientTimeout = %s", cfg.ClientTimeout)
	}
}
