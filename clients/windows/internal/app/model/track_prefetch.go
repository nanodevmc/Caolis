package model

import (
	"context"
	"sync"

	"github.com/gopxl/beep/v2"

	"github.com/nanodevmc/caolis/internal/domain"
)

// trackPrefetch is managed on the UI thread. Each job opens a stream in the
// background; its download continues until playback claims it or it is removed.
type trackPrefetch struct {
	jobs map[string]*prefetchJob
	open func(context.Context, domain.Track) (*pcmSource, error)
}

type prefetchJob struct {
	cancel context.CancelFunc
	ready  chan struct{}
	source *pcmSource
	err    error
}

func (p *trackPrefetch) retain(tracks []domain.Track) map[string]bool {
	wanted := make(map[string]bool, len(tracks))
	for _, t := range tracks {
		if t.ID != "" && t.Path == "" && t.StreamURL != "" && !t.Preview {
			wanted[t.ID] = true
		}
	}
	for id, job := range p.jobs {
		if !wanted[id] {
			delete(p.jobs, id)
			job.discard()
		}
	}
	return wanted
}

func (p *trackPrefetch) update(tracks []domain.Track) {
	wanted := p.retain(tracks)
	if p.jobs == nil {
		p.jobs = make(map[string]*prefetchJob)
	}
	for _, t := range tracks {
		if !wanted[t.ID] || p.jobs[t.ID] != nil {
			continue
		}
		ctx, cancel := context.WithCancel(context.Background())
		job := &prefetchJob{cancel: cancel, ready: make(chan struct{})}
		p.jobs[t.ID] = job
		go func(t domain.Track, job *prefetchJob) {
			defer close(job.ready)
			job.source, job.err = retryAudioOpen(ctx, func() (*pcmSource, error) { return p.open(ctx, t) })
		}(t, job)
	}
}

// claim transfers ownership to playback, including any download still running.
func (p *trackPrefetch) claim(id string) *prefetchJob {
	job := p.jobs[id]
	delete(p.jobs, id)
	return job
}

func (j *prefetchJob) discard() {
	if j == nil {
		return
	}
	j.cancel()
	go func() {
		<-j.ready
		if j.source != nil {
			_ = j.source.decoder.Close()
		}
	}()
}

func (j *prefetchJob) wait(ctx context.Context) (*pcmSource, error) {
	select {
	case <-ctx.Done():
		j.discard()
		return nil, ctx.Err()
	case <-j.ready:
	}
	if ctx.Err() != nil {
		j.discard()
		return nil, ctx.Err()
	}
	if j.err != nil || j.source == nil {
		j.cancel()
		return nil, j.err
	}
	if j.source.network != nil {
		if err := j.source.network.Failure(); err != nil {
			j.discard()
			return nil, err
		}
	}
	j.source.decoder = &cancelOnCloseDecoder{StreamSeekCloser: j.source.decoder, cancel: j.cancel}
	return j.source, nil
}

// The claimed stream keeps its context until the decoder is closed by playback.
type cancelOnCloseDecoder struct {
	beep.StreamSeekCloser
	cancel context.CancelFunc
	once   sync.Once
	err    error
}

func (d *cancelOnCloseDecoder) Close() error {
	d.once.Do(func() {
		defer d.cancel()
		d.err = d.StreamSeekCloser.Close()
	})
	return d.err
}
