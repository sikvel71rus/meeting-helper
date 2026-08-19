package speech

import "context"

type Client interface {
	Transcribe(ctx context.Context, filePath string) (string, error)
}
