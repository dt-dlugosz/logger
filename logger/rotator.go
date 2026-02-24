package logger

import (
	"compress/gzip"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

type rotator struct {
	mu            sync.Mutex
	dir           string
	baseName      string
	path          string
	sizeThreshold int64
	interval      time.Duration
	compress      bool
	current       *os.File
	currentSize   int64
	lastRotate    time.Time
}

func newRotator(path string, sizeThreshold int64, interval time.Duration, compress bool) (*rotator, error) {
	dir := filepath.Dir(path)
	base := filepath.Base(path)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return nil, err
	}

	r := &rotator{
		dir:           dir,
		baseName:      base,
		path:          path,
		sizeThreshold: sizeThreshold,
		interval:      interval,
		compress:      compress,
	}

	if err := r.openNew(); err != nil {
		return nil, err
	}

	return r, nil
}

func (r *rotator) openNew() error {
	file, err := os.OpenFile(r.path, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o644)
	if err != nil {
		return err
	}

	info, err := file.Stat()
	if err != nil {
		file.Close()
		return err
	}

	r.current = file
	r.currentSize = info.Size()
	r.lastRotate = time.Now()
	return nil
}

func (r *rotator) Write(p []byte) (int, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	if r.needsRotation(len(p)) {
		if err := r.rotate(); err != nil {
			return 0, err
		}
	}

	n, err := r.current.Write(p)
	if err != nil {
		return n, err
	}

	r.currentSize += int64(n)
	return n, nil
}

func (r *rotator) needsRotation(next int) bool {
	if r.current == nil {
		return true
	}
	if r.sizeThreshold > 0 && r.currentSize+int64(next) >= r.sizeThreshold {
		return true
	}
	if r.interval > 0 && time.Since(r.lastRotate) >= r.interval {
		return true
	}
	return false
}

func (r *rotator) rotate() error {
	if r.current != nil {
		if err := r.current.Close(); err != nil {
			return err
		}
	}

	rotatedPath := r.rotationFilename()
	if err := os.Rename(r.path, rotatedPath); err != nil {
		return err
	}

	if r.compress {
		if err := compressFile(rotatedPath); err != nil {
			return err
		}
	}

	if err := r.openNew(); err != nil {
		return err
	}

	r.lastRotate = time.Now()
	return nil
}

func (r *rotator) Close() error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.current == nil {
		return nil
	}
	return r.current.Close()
}

func (r *rotator) rotationFilename() string {
	ext := filepath.Ext(r.baseName)
	name := strings.TrimSuffix(r.baseName, ext)
	timeStamp := time.Now().UTC().Format("20060102-150405.000000")

	if ext == "" {
		return filepath.Join(r.dir, fmt.Sprintf("%s-%s", name, timeStamp))
	}
	return filepath.Join(r.dir, fmt.Sprintf("%s-%s%s", name, timeStamp, ext))
}

func compressFile(path string) error {
	reader, err := os.Open(path)
	if err != nil {
		return err
	}
	defer reader.Close()

	outPath := path + ".gz"
	writer, err := os.OpenFile(outPath, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, 0o644)
	if err != nil {
		return err
	}
	defer writer.Close()

	gz := gzip.NewWriter(writer)
	if _, err := io.Copy(gz, reader); err != nil {
		gz.Close()
		return err
	}
	if err := gz.Close(); err != nil {
		return err
	}

	return os.Remove(path)
}
