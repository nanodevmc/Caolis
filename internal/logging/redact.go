package logging

import (
	"io"
	"regexp"
)

var webAddress = regexp.MustCompile(`(?i)https?://[^\s"<>]+`)

type redactingWriter struct{ destination io.Writer }

// RedactURLs prevents signed stream addresses and query credentials from
// reaching the log, including errors wrapped by the HTTP client.
func RedactURLs(destination io.Writer) io.Writer {
	return redactingWriter{destination: destination}
}

func (w redactingWriter) Write(p []byte) (int, error) {
	clean := webAddress.ReplaceAll(p, []byte("[redacted URL]"))
	n, err := w.destination.Write(clean)
	if err != nil {
		return 0, err
	}
	if n != len(clean) {
		return 0, io.ErrShortWrite
	}
	return len(p), nil
}
