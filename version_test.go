package caolis

import (
	"strings"
	"testing"
)

func TestUserAgentsUseReleaseVersion(t *testing.T) {
	for _, agent := range []string{UserAgent(), BrowserUserAgent()} {
		if !strings.Contains(agent, "Caolis/"+Version()) {
			t.Fatalf("user agent %q does not include release version %q", agent, Version())
		}
	}
}
