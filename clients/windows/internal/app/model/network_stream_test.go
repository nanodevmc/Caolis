package model

import "io"

type fakeNetworkStream struct {
	err               error
	complete, aborted bool
}

func (s *fakeNetworkStream) Read([]byte) (int, error) { return 0, io.EOF }
func (s *fakeNetworkStream) Close() error             { return nil }
func (s *fakeNetworkStream) Abort()                   { s.aborted = true }
func (s *fakeNetworkStream) Failure() error           { return s.err }
func (s *fakeNetworkStream) Discard()                 { s.complete, s.aborted = false, true }
