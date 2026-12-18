package main

// outputSwitch serializes driver operations away from the UI thread. Its
// state and callbacks are used only on the UI thread.
type outputSwitch struct {
	selected, target string
	ready, busy      bool
	reopen           bool
	closed           bool
	done             chan struct{}
	run              func(string, bool) (string, bool, error)
	post             func(func())
	changed          func(error)
}

func newOutputSwitch(run func(string, bool) (string, bool, error), post func(func()), changed func(error)) *outputSwitch {
	return &outputSwitch{ready: true, done: make(chan struct{}), run: run, post: post, changed: changed}
}

func (s *outputSwitch) request(target string) {
	if s.closed {
		return
	}
	if s.target != target {
		s.reopen = false
	}
	s.target = target
	s.start()
}

func (s *outputSwitch) reopenDefault() {
	if s.closed || s.busy || s.selected != "" || s.target != "" {
		return
	}
	s.reopen = true
	s.start()
}

func (s *outputSwitch) start() {
	if s.closed || s.busy || s.ready && s.selected == s.target && !s.reopen {
		return
	}
	target, reopen := s.target, s.reopen
	s.reopen = false
	s.busy = true
	go func() {
		selected, ready, err := s.run(target, reopen)
		select {
		case <-s.done:
			return
		default:
		}
		s.post(func() {
			if s.closed {
				return
			}
			s.selected, s.ready, s.busy = selected, ready, false
			if s.target != target || s.reopen {
				s.start()
				err = nil // The user has already selected another output.
			}
			s.changed(err)
		})
	}()
}

func (s *outputSwitch) close() {
	if !s.closed {
		s.closed = true
		close(s.done)
	}
}
