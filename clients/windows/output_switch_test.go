//go:build windows

package main

import (
	"errors"
	"reflect"
	"testing"
	"time"
)

func TestSwitchOutputRestoresOrRemainsRetryable(t *testing.T) {
	broken := errors.New("driver failed")
	for _, test := range []struct {
		name, current, target string
		active, reopen        bool
		fail                  map[string]bool
		want                  string
		ready                 bool
		calls                 []string
	}{
		{"unchanged", "headphones", "headphones", true, false, nil, "headphones", true, nil},
		{"switch", "", "headphones", true, false, nil, "headphones", true, []string{"close", "open:headphones"}},
		{"restore", "speakers", "headphones", true, false, map[string]bool{"headphones": true}, "speakers", true, []string{"close", "open:headphones", "open:speakers"}},
		{"both fail", "speakers", "headphones", true, false, map[string]bool{"headphones": true, "speakers": true}, "", false, []string{"close", "open:headphones", "open:speakers"}},
		{"reopen default", "", "", true, true, nil, "", true, []string{"close", "open:"}},
		{"retry default", "", "", false, false, nil, "", true, []string{"open:"}},
	} {
		t.Run(test.name, func(t *testing.T) {
			var calls []string
			selected, ready, err := switchOutputDevice(test.current, test.active, test.target, test.reopen, func() {
				calls = append(calls, "close")
			}, func(id string) error {
				calls = append(calls, "open:"+id)
				if test.fail[id] {
					return broken
				}
				return nil
			})
			if selected != test.want || ready != test.ready || !reflect.DeepEqual(calls, test.calls) || (err != nil) != (len(test.fail) > 0) {
				t.Fatalf("selected=%q ready=%v err=%v calls=%v", selected, ready, err, calls)
			}
		})
	}
}

func TestOutputSwitchCoalescesRequestsWithoutBlockingUI(t *testing.T) {
	type request struct {
		id     string
		reopen bool
	}
	started := make(chan request, 4)
	release := make(chan struct{}, 4)
	posts := make(chan func(), 4)
	changes := 0
	s := newOutputSwitch(func(id string, reopen bool) (string, bool, error) {
		started <- request{id, reopen}
		<-release
		return id, true, nil
	}, func(f func()) { posts <- f }, func(error) { changes++ })
	waitStart := func(want request) {
		t.Helper()
		select {
		case got := <-started:
			if got != want {
				t.Fatalf("request %+v, want %+v", got, want)
			}
		case <-time.After(3 * time.Second):
			t.Fatal("switch did not start")
		}
	}
	waitPost := func() {
		t.Helper()
		select {
		case f := <-posts:
			f()
		case <-time.After(3 * time.Second):
			t.Fatal("switch did not post")
		}
	}
	s.request("headphones")
	waitStart(request{"headphones", false})
	s.request("other")
	s.request("speakers")
	release <- struct{}{}
	waitPost()
	waitStart(request{"speakers", false})
	release <- struct{}{}
	waitPost()
	if s.selected != "speakers" || s.busy || changes != 2 {
		t.Fatalf("unexpected state: %+v, changes=%d", s, changes)
	}
	s.request("")
	waitStart(request{"", false})
	release <- struct{}{}
	waitPost()
	s.reopenDefault()
	waitStart(request{"", true})
	s.close()
	release <- struct{}{}
}
