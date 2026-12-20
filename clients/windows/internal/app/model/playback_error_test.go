package model

import (
	"context"
	"errors"
	"fmt"
	"net/url"
	"testing"
)

func TestRetryAudioOpen(t *testing.T) {
	t.Run("transient connection", func(t *testing.T) {
		calls := 0
		_, err := retryAudioOpen(context.Background(), func() (*pcmSource, error) {
			calls++
			if calls < 2 {
				return nil, &url.Error{Op: "Get", Err: errors.New("connection reset")}
			}
			return nil, nil
		})
		if err != nil || calls != 2 {
			t.Fatalf("calls=%d err=%v", calls, err)
		}
	})
	t.Run("canceled", func(t *testing.T) {
		ctx, cancel := context.WithCancel(context.Background())
		cancel()
		calls := 0
		_, err := retryAudioOpen(ctx, func() (*pcmSource, error) {
			calls++
			return nil, &url.Error{Op: "Get", Err: errors.New("connection reset")}
		})
		if err == nil || calls != 1 {
			t.Fatalf("calls=%d err=%v", calls, err)
		}
	})
}

func TestPlaybackFailureReasonOmitsSignedURL(t *testing.T) {
	err := fmt.Errorf("open: %w", &url.Error{
		Op: "Get", URL: "https://example.org/audio?token=secret",
		Err: errors.New("connection refused"),
	})
	if got := playbackFailureReason(err); got != "connection refused" {
		t.Fatalf("unexpected reason %q", got)
	}
}
