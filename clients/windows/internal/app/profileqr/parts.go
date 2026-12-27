package profileqr

import (
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"fmt"
	"strconv"
	"strings"
)

const (
	framePrefix  = "CAOLIS4/"
	alphabet     = "0123456789ABCDEFGHIJKLMNOPQRSTUVWXYZ $%*+-./:"
	partSize     = 300
	maxParts     = 64
	legacyPrefix = "caolis-profile:v3:"
)

// Split uses QR alphanumeric mode and small symbols. The code remains separate
// from every frame. The hash identifies a set; AES-GCM authenticates its data.
func Split(payload string) ([]string, error) {
	if !strings.HasPrefix(payload, legacyPrefix) || len(payload) > 12000 {
		return nil, errors.New("invalid profile envelope")
	}
	raw, err := base64.RawURLEncoding.DecodeString(strings.TrimPrefix(payload, legacyPrefix))
	if err != nil || len(raw) == 0 {
		return nil, errors.New("invalid profile envelope")
	}
	encoded := encode45(raw)
	n := (len(encoded) + partSize - 1) / partSize
	if n > maxParts {
		return nil, errors.New("profile requires too many QR symbols")
	}
	sum := sha256.Sum256(raw)
	id := strings.ToUpper(hex.EncodeToString(sum[:8]))
	frames := make([]string, n)
	for i := range frames {
		frames[i] = fmt.Sprintf("%s%s/%02d/%02d:%s:", framePrefix, id, i+1, n, encoded[i*partSize:min(len(encoded), (i+1)*partSize)])
	}
	return frames, nil
}

func IsFrame(s string) bool { return strings.HasPrefix(s, framePrefix) }

type frame struct {
	id           string
	index, total int
	data         string
}

func parseFrame(s string) (frame, error) {
	bad := errors.New("invalid profile QR frame")
	if !IsFrame(s) || len(s) > partSize+32 || !strings.HasSuffix(s, ":") {
		return frame{}, bad
	}
	s = strings.TrimSuffix(s, ":")
	head, data, ok := strings.Cut(strings.TrimPrefix(s, framePrefix), ":")
	if !ok || len(data) == 0 || len(data) > partSize {
		return frame{}, bad
	}
	fields := strings.Split(head, "/")
	if len(fields) != 3 || len(fields[0]) != 16 || len(fields[1]) != 2 || len(fields[2]) != 2 {
		return frame{}, bad
	}
	if _, err := hex.DecodeString(fields[0]); err != nil || strings.ToUpper(fields[0]) != fields[0] {
		return frame{}, bad
	}
	i, e1 := strconv.Atoi(fields[1])
	n, e2 := strconv.Atoi(fields[2])
	if e1 != nil || e2 != nil || i < 1 || n < 1 || i > n || n > maxParts {
		return frame{}, bad
	}
	for _, c := range data {
		if !strings.ContainsRune(alphabet, c) {
			return frame{}, bad
		}
	}
	return frame{fields[0], i, n, data}, nil
}

// Collector accepts frames in any order and ignores duplicate scans.
// Switching sets starts a fresh collection.
type Collector struct {
	id    string
	total int
	parts map[int]string
}

func (c *Collector) Add(s string) (payload string, received, total int, err error) {
	f, err := parseFrame(s)
	if err != nil {
		return "", 0, 0, err
	}
	if c.id != f.id || c.total != f.total {
		c.id, c.total, c.parts = f.id, f.total, make(map[int]string)
	}
	if prior, ok := c.parts[f.index]; ok && prior != f.data {
		return "", len(c.parts), c.total, errors.New("conflicting QR frame")
	}
	c.parts[f.index] = f.data
	if len(c.parts) < c.total {
		return "", len(c.parts), c.total, nil
	}
	var b strings.Builder
	for i := 1; i <= c.total; i++ {
		b.WriteString(c.parts[i])
	}
	raw, err := decode45(b.String())
	if err != nil {
		*c = Collector{}
		return "", 0, 0, err
	}
	sum := sha256.Sum256(raw)
	if strings.ToUpper(hex.EncodeToString(sum[:8])) != c.id {
		*c = Collector{}
		return "", 0, 0, errors.New("QR frame checksum mismatch")
	}
	*c = Collector{}
	return legacyPrefix + base64.RawURLEncoding.EncodeToString(raw), f.total, f.total, nil
}

func encode45(b []byte) string {
	var out strings.Builder
	out.Grow((len(b)*3 + 1) / 2)
	for len(b) >= 2 {
		n := int(b[0])*256 + int(b[1])
		out.WriteByte(alphabet[n%45])
		out.WriteByte(alphabet[n/45%45])
		out.WriteByte(alphabet[n/2025])
		b = b[2:]
	}
	if len(b) == 1 {
		n := int(b[0])
		out.WriteByte(alphabet[n%45])
		out.WriteByte(alphabet[n/45])
	}
	return out.String()
}

func decode45(s string) ([]byte, error) {
	if len(s)%3 == 1 {
		return nil, errors.New("invalid base45 length")
	}
	out := make([]byte, 0, len(s)*2/3)
	value := func(c byte) int { return strings.IndexByte(alphabet, c) }
	for len(s) >= 3 {
		a, b, c := value(s[0]), value(s[1]), value(s[2])
		n := a + b*45 + c*2025
		if a < 0 || b < 0 || c < 0 || n > 65535 {
			return nil, errors.New("invalid base45 data")
		}
		out = append(out, byte(n/256), byte(n))
		s = s[3:]
	}
	if len(s) == 2 {
		a, b := value(s[0]), value(s[1])
		n := a + b*45
		if a < 0 || b < 0 || n > 255 {
			return nil, errors.New("invalid base45 data")
		}
		out = append(out, byte(n))
	}
	return out, nil
}
