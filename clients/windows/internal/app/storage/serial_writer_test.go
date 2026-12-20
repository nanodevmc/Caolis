package storage

import (
	"errors"
	"reflect"
	"testing"
	"time"
)

func TestSerialWriterDrainsEveryEventInOrder(t *testing.T) {
	posts := make(chan func(), 10)
	w := NewSerialWriter(func(f func()) { posts <- f })
	started, release := make(chan struct{}), make(chan struct{})
	var written, completed []int
	w.Submit(func() error {
		close(started)
		<-release
		written = append(written, 0)
		return nil
	}, func(err error) { completed = append(completed, 0) })
	<-started
	for i := 1; i < 10; i++ {
		w.Submit(func() error {
			written = append(written, i)
			if i == 5 {
				return errors.New("test failure")
			}
			return nil
		}, func(err error) {
			if (err != nil) != (i == 5) {
				t.Errorf("event %d: unexpected error %v", i, err)
			}
			completed = append(completed, i)
		})
	}
	closed := make(chan struct{})
	go func() { w.Close(); close(closed) }()
	select {
	case <-closed:
		t.Fatal("close returned before the pending write")
	case <-time.After(10 * time.Millisecond):
	}
	close(release)
	<-closed
	for len(posts) > 0 {
		(<-posts)()
	}
	want := []int{0, 1, 2, 3, 4, 5, 6, 7, 8, 9}
	if !reflect.DeepEqual(written, want) || !reflect.DeepEqual(completed, want) {
		t.Fatalf("written %v, completed %v", written, completed)
	}
	w.Close() // closing twice is safe
}
