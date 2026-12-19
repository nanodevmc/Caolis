//go:build windows

package main

import "testing"

func TestReleaseLinesPreserveBullets(t *testing.T) {
	lines := releaseLines("  - A long release note that must remain one complete item even on a narrow window.\r\n\r\n- Second item")
	if len(lines) != 2 || lines[0] != "- A long release note that must remain one complete item even on a narrow window." || lines[1] != "- Second item" {
		t.Fatalf("unexpected release lines: %#v", lines)
	}
}
