package main

import "sync"

type writeJob struct {
	write func() error
	done  func(error)
}

// serialWriter keeps ordered disk writes off the UI thread and drains on close.
type serialWriter struct {
	mu      sync.Mutex
	post    func(func())
	jobs    []writeJob
	wake    chan struct{}
	done    chan struct{}
	started bool
	closed  bool
}

func newSerialWriter(post func(func())) *serialWriter {
	return &serialWriter{post: post, wake: make(chan struct{}, 1), done: make(chan struct{})}
}

func (w *serialWriter) submit(write func() error, done func(error)) {
	w.mu.Lock()
	defer w.mu.Unlock()
	if w.closed {
		return
	}
	w.jobs = append(w.jobs, writeJob{write, done})
	if !w.started {
		w.started = true
		go w.run()
	}
	select {
	case w.wake <- struct{}{}:
	default:
	}
}

func (w *serialWriter) run() {
	defer close(w.done)
	for range w.wake {
		for {
			w.mu.Lock()
			jobs, closed := w.jobs, w.closed
			w.jobs = nil
			w.mu.Unlock()
			for _, job := range jobs {
				err := job.write()
				if job.done != nil {
					w.post(func() { job.done(err) })
				}
			}
			if len(jobs) == 0 {
				if closed {
					return
				}
				break
			}
		}
	}
}

func (w *serialWriter) close() {
	w.mu.Lock()
	if !w.closed {
		w.closed = true
		if !w.started {
			close(w.done)
		} else {
			select {
			case w.wake <- struct{}{}:
			default:
			}
		}
	}
	w.mu.Unlock()
	<-w.done
}
