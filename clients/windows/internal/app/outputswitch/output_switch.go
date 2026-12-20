package outputswitch

import "errors"

// outputSwitch serializes driver operations away from the UI thread. Its
// state and callbacks are used only on the UI thread.
type Switch struct {
	selected, target string
	ready, busy      bool
	reopen           bool
	closed           bool
	done             chan struct{}
	run              func(string, bool) (string, bool, error)
	post             func(func())
	changed          func(error)
}

func New(run func(string, bool) (string, bool, error), post func(func()), changed func(error)) *Switch {
	return &Switch{ready: true, done: make(chan struct{}), run: run, post: post, changed: changed}
}

func (s *Switch) Request(target string) {
	if s.closed {
		return
	}
	if s.target != target {
		s.reopen = false
	}
	s.target = target
	s.start()
}

func (s *Switch) ReopenDefault() {
	if s.closed || s.busy || s.selected != "" || s.target != "" {
		return
	}
	s.reopen = true
	s.start()
}

func (s *Switch) start() {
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

func (s *Switch) Close() {
	if !s.closed {
		s.closed = true
		close(s.done)
	}
}

func (s *Switch) Selected() string { return s.selected }
func (s *Switch) Busy() bool       { return s.busy }
func (s *Switch) Ready() bool      { return s.ready }

// Restore the previous output if a driver rejects a change. A failed restore
// remains retryable even when the requested device was the system default.
func SwitchOutputDevice(current string, active bool, target string, reopen bool, closeDevice func(), openDevice func(string) error) (string, bool, error) {
	if active && current == target && !reopen {
		return current, true, nil
	}
	if active {
		closeDevice()
	}
	if err := openDevice(target); err != nil {
		fallback := current
		if !active {
			fallback = ""
		}
		if fallback == target {
			return "", false, err
		}
		if restoreErr := openDevice(fallback); restoreErr != nil {
			return "", false, errors.Join(err, restoreErr)
		}
		return fallback, true, err
	}
	return target, true, nil
}
