package model

import (
	"context"
	"errors"
	"sync/atomic"
	"testing"
	"time"

	"github.com/gopxl/beep/v2"

	"github.com/nanodevmc/caolis/internal/domain"
)

type prefetchTestDecoder struct {
	beep.StreamSeekCloser
	closed chan struct{}
}

func (d *prefetchTestDecoder) Close() error { close(d.closed); return nil }

func TestPrefetchRetainsAndTransfersRunningDownloads(t *testing.T) {
	var opens atomic.Int32
	decoders := map[string]*prefetchTestDecoder{}
	for _, id := range []string{"b", "c", "d", "e"} {
		decoders[id] = &prefetchTestDecoder{closed: make(chan struct{})}
	}
	p := &trackPrefetch{open: func(_ context.Context, track domain.Track) (*pcmSource, error) {
		opens.Add(1)
		return &pcmSource{decoder: decoders[track.ID]}, nil
	}}
	track := func(id string) domain.Track { return domain.Track{ID: id, StreamURL: "https://example.test/" + id} }
	p.update([]domain.Track{track("b"), track("c"), track("d")})
	for _, job := range p.jobs {
		<-job.ready
	}
	claimed := p.claim("b")
	p.update([]domain.Track{track("c"), track("d"), track("e")})
	<-p.jobs["e"].ready
	if got := opens.Load(); got != 4 {
		t.Fatalf("opened %d streams, want 4", got)
	}
	source, err := claimed.wait(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	_ = source.decoder.Close()
	<-decoders["b"].closed
	p.update(nil)
	for _, id := range []string{"c", "d", "e"} {
		select {
		case <-decoders[id].closed:
		case <-time.After(5 * time.Second):
			t.Fatalf("discarded %s was not closed", id)
		}
	}
}

func TestPrefetchCancellationAndLocalFiles(t *testing.T) {
	started := make(chan struct{})
	p := &trackPrefetch{open: func(ctx context.Context, _ domain.Track) (*pcmSource, error) {
		close(started)
		<-ctx.Done()
		return nil, ctx.Err()
	}}
	p.update([]domain.Track{{ID: "local", Path: "song.mp3"}, {ID: "preview", StreamURL: "https://example.test/p", Preview: true},
		{ID: "remote", StreamURL: "https://example.test/r"}})
	if len(p.jobs) != 1 {
		t.Fatalf("unexpected jobs: %v", p.jobs)
	}
	<-started
	job := p.claim("remote")
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := job.wait(ctx); !errors.Is(err, context.Canceled) {
		t.Fatalf("wait: %v", err)
	}
	select {
	case <-job.ready:
	case <-time.After(5 * time.Second):
		t.Fatal("cancelled download did not stop")
	}
}

func TestPrefetchRejectsFailedDownload(t *testing.T) {
	failure := errors.New("connection interrupted")
	decoder := &prefetchTestDecoder{closed: make(chan struct{})}
	ready := make(chan struct{})
	close(ready)
	_, cancel := context.WithCancel(context.Background())
	job := &prefetchJob{ready: ready, cancel: cancel, source: &pcmSource{
		decoder: decoder, network: &fakeNetworkStream{err: failure},
	}}
	if _, err := job.wait(context.Background()); !errors.Is(err, failure) {
		t.Fatalf("got %v, want %v", err, failure)
	}
	select {
	case <-decoder.closed:
	case <-time.After(5 * time.Second):
		t.Fatal("failed download was not closed")
	}
}
