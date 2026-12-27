package logging

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sync"
	"time"
)

const maxFileSize = 5 << 20

type File struct {
	mu   sync.Mutex
	path string
	file *os.File
}

func Open(path string) (*File, error) {
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return nil, err
	}
	if info, err := os.Stat(path); err == nil && info.Size() >= maxFileSize {
		_ = os.Remove(path + ".1")
		if err := os.Rename(path, path+".1"); err != nil {
			return nil, err
		}
	}
	file, err := os.OpenFile(path, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o600)
	if err != nil {
		return nil, err
	}
	return &File{path: path, file: file}, nil
}

func (f *File) Write(p []byte) (int, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if info, err := f.file.Stat(); err == nil && info.Size()+int64(len(p)) > maxFileSize {
		_ = f.file.Close()
		_ = os.Remove(f.path + ".1")
		if err := os.Rename(f.path, f.path+".1"); err != nil {
			return 0, err
		}
		file, err := os.OpenFile(f.path, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o600)
		if err != nil {
			return 0, err
		}
		f.file = file
	}
	return f.file.Write(p)
}

func (f *File) Close() error {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.file.Close()
}

func (f *File) Writer(stdout io.Writer) io.Writer { return io.MultiWriter(stdout, f) }

func Line(level, message string) string {
	return fmt.Sprintf("%s [%s] %s\n", time.Now().Format(time.RFC3339Nano), level, message)
}
