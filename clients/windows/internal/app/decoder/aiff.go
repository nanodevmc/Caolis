package decoder

import (
	"encoding/binary"
	"errors"
	"io"
	"math"
	"os"

	"github.com/gopxl/beep/v2"
)

// AIFF PCM is decoded directly because Windows Media Foundation does not
// provide an AIFF file source on every installation.
type aiffDecoder struct {
	file                   *os.File
	start                  int64
	frames, position       int
	channels, bits, stride int
	little                 bool
	buffer                 []byte
	err                    error
}

func DecodeAIFF(f *os.File) (beep.StreamSeekCloser, beep.Format, error) {
	bad := errors.New("invalid or unsupported AIFF")
	var format beep.Format
	info, err := f.Stat()
	if err != nil {
		return nil, format, err
	}
	var header [12]byte
	if _, err := f.ReadAt(header[:], 0); err != nil || string(header[:4]) != "FORM" ||
		(string(header[8:]) != "AIFF" && string(header[8:]) != "AIFC") {
		return nil, format, bad
	}
	compressed := string(header[8:]) == "AIFC"
	end := int64(binary.BigEndian.Uint32(header[4:8])) + 8
	if end < 12 || end > info.Size() {
		return nil, format, bad
	}
	var channels, bits, frames, rate int
	var start, available int64
	var little bool
	for pos := int64(12); pos+8 <= end; {
		var chunk [8]byte
		if _, err := f.ReadAt(chunk[:], pos); err != nil {
			return nil, format, bad
		}
		size := int64(binary.BigEndian.Uint32(chunk[4:]))
		data := pos + 8
		if size > end-data {
			return nil, format, bad
		}
		switch string(chunk[:4]) {
		case "COMM":
			minimum := int64(18)
			if compressed {
				minimum = 22
			}
			if size < minimum {
				return nil, format, bad
			}
			var comm [22]byte
			if _, err := f.ReadAt(comm[:minimum], data); err != nil {
				return nil, format, bad
			}
			channels = int(binary.BigEndian.Uint16(comm[:2]))
			frames = int(binary.BigEndian.Uint32(comm[2:6]))
			bits = int(binary.BigEndian.Uint16(comm[6:8]))
			exponent := binary.BigEndian.Uint16(comm[8:10])
			if exponent&0x8000 != 0 || exponent == 0 || exponent == 0x7fff {
				return nil, format, bad
			}
			frequency := math.Ldexp(float64(binary.BigEndian.Uint64(comm[10:18])), int(exponent)-16383-63)
			if math.IsNaN(frequency) || frequency < 8000 || frequency > 384000 {
				return nil, format, bad
			}
			rate = int(math.Round(frequency))
			if compressed {
				switch string(comm[18:22]) {
				case "NONE", "twos":
				case "sowt":
					little = true
				default:
					return nil, format, bad
				}
			}
		case "SSND":
			if size < 8 {
				return nil, format, bad
			}
			var sound [8]byte
			if _, err := f.ReadAt(sound[:], data); err != nil {
				return nil, format, bad
			}
			offset := int64(binary.BigEndian.Uint32(sound[:4]))
			if offset > size-8 {
				return nil, format, bad
			}
			start, available = data+8+offset, size-8-offset
		}
		pos = data + size + size%2
	}
	if channels < 1 || channels > 8 || frames < 1 || rate == 0 ||
		(bits != 8 && bits != 16 && bits != 24 && bits != 32) || start == 0 {
		return nil, format, bad
	}
	stride := channels * (bits / 8)
	if int64(frames)*int64(stride) > available {
		return nil, format, bad
	}
	d := &aiffDecoder{file: f, start: start, frames: frames, channels: channels,
		bits: bits, stride: stride, little: little}
	return d, beep.Format{SampleRate: beep.SampleRate(rate), NumChannels: 2, Precision: 2}, nil
}

func (d *aiffDecoder) sample(b []byte) float64 {
	var value int32
	switch d.bits {
	case 8:
		value = int32(int8(b[0]))
	case 16:
		if d.little {
			value = int32(int16(binary.LittleEndian.Uint16(b)))
		} else {
			value = int32(int16(binary.BigEndian.Uint16(b)))
		}
	case 24:
		if d.little {
			value = int32(uint32(b[0]) | uint32(b[1])<<8 | uint32(b[2])<<16)
		} else {
			value = int32(uint32(b[2]) | uint32(b[1])<<8 | uint32(b[0])<<16)
		}
		value = value << 8 >> 8
	case 32:
		if d.little {
			value = int32(binary.LittleEndian.Uint32(b))
		} else {
			value = int32(binary.BigEndian.Uint32(b))
		}
	}
	return float64(value) / math.Ldexp(1, d.bits-1)
}

func (d *aiffDecoder) Stream(dst [][2]float64) (int, bool) {
	if d.err != nil || d.file == nil || d.position >= d.frames || len(dst) == 0 {
		return 0, false
	}
	n := min(len(dst), d.frames-d.position, 4096)
	if cap(d.buffer) < n*d.stride {
		d.buffer = make([]byte, n*d.stride)
	}
	buf := d.buffer[:n*d.stride]
	read, err := d.file.ReadAt(buf, d.start+int64(d.position)*int64(d.stride))
	if err != nil && err != io.EOF {
		d.err = err
	}
	if read < len(buf) {
		d.err = io.ErrUnexpectedEOF
	}
	n = read / d.stride
	width := d.bits / 8
	for i := 0; i < n; i++ {
		frame := buf[i*d.stride:]
		left, right := d.sample(frame), d.sample(frame)
		if d.channels > 1 {
			right = d.sample(frame[width:])
		}
		for ch := 2; ch < d.channels; ch++ {
			v := d.sample(frame[ch*width:]) * 0.35
			if ch == 2 {
				left, right = left+v, right+v
			} else if ch%2 == 0 {
				left += v
			} else {
				right += v
			}
		}
		dst[i] = [2]float64{max(-1, min(1, left)), max(-1, min(1, right))}
	}
	d.position += n
	return n, n > 0
}

func (d *aiffDecoder) Err() error    { return d.err }
func (d *aiffDecoder) Len() int      { return d.frames }
func (d *aiffDecoder) Position() int { return d.position }
func (d *aiffDecoder) Seek(pos int) error {
	if pos < 0 || pos > d.frames || d.file == nil {
		return errors.New("invalid AIFF seek")
	}
	d.position, d.err = pos, nil
	return nil
}
func (d *aiffDecoder) Close() error {
	if d.file == nil {
		return nil
	}
	err := d.file.Close()
	d.file = nil
	return err
}
