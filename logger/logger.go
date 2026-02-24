package logger

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"time"
)

// Level describes the severity of a log entry.
type Level int

const (
	LevelFatal Level = iota
	LevelError
	LevelWarn
	LevelInfo
	LevelDebug
	LevelTrace
)

var levelNames = []string{
	"FATAL",
	"ERROR",
	"WARN",
	"INFO",
	"DEBUG",
	"TRACE",
}

// String returns the textual representation of the level.
func (l Level) String() string {
	if int(l) < 0 || int(l) >= len(levelNames) {
		return "UNKNOWN"
	}
	return levelNames[int(l)]
}

// SourceInfoGranularity controls when file/line information is emitted.
type SourceInfoGranularity int

const (
	SourceInfoNever SourceInfoGranularity = iota
	SourceInfoErrorAndBelow
	SourceInfoAlways
)

// Config configures a logger instance.
type Config struct {
	AppName           string
	Level             Level
	OutputPath        string
	RotateSizeBytes   int64
	RotateInterval    time.Duration
	CompressRotated   bool
	SourceInfoSetting SourceInfoGranularity
}

const (
	defaultLogPath      = "logs/app.log"
	defaultRotateSize   = 10 * 1024 * 1024
	defaultRotatePeriod = 24 * time.Hour
)

// NewConfig creates a Config with mandatory fields plus optional overrides.
// Mandatory fields: appName, level, outputPath.
// Optional fields (pass zero value for defaults): rotateSizeBytes, rotateInterval, compressRotated, sourceInfo.
func NewConfig(appName string, level Level, outputPath string, rotateSizeBytes int64, rotateInterval time.Duration, compressRotated bool, sourceInfo SourceInfoGranularity) Config {
	return applyDefaultConfig(Config{
		AppName:           appName,
		Level:             level,
		OutputPath:        outputPath,
		RotateSizeBytes:   rotateSizeBytes,
		RotateInterval:    rotateInterval,
		CompressRotated:   compressRotated,
		SourceInfoSetting: sourceInfo,
	})
}

// DefaultConfig returns a Config populated with reasonable defaults.
// Mandatory fields: appName.
// Optional fields (internally defaulted): level, outputPath, rotateSizeBytes, rotateInterval, compressRotated, sourceInfo.
func DefaultConfig(appName string) Config {
	return NewConfig(
		appName,
		LevelInfo,
		defaultLogPath,
		defaultRotateSize,
		defaultRotatePeriod,
		false,
		SourceInfoErrorAndBelow,
	)
}

func applyDefaultConfig(cfg Config) Config {
	if cfg.OutputPath == "" {
		cfg.OutputPath = defaultLogPath
	}
	if cfg.Level < LevelFatal || cfg.Level > LevelTrace {
		cfg.Level = LevelInfo
	}
	if cfg.RotateSizeBytes <= 0 {
		cfg.RotateSizeBytes = defaultRotateSize
	}
	if cfg.RotateInterval <= 0 {
		cfg.RotateInterval = defaultRotatePeriod
	}
	if cfg.SourceInfoSetting < SourceInfoNever || cfg.SourceInfoSetting > SourceInfoAlways {
		cfg.SourceInfoSetting = SourceInfoErrorAndBelow
	}
	return cfg
}

// Logger writes structured log entries to a file with rotation support.
type Logger struct {
	cfg     Config
	rotator *rotator
}

// New creates a logger based on the supplied configuration.
func New(cfg Config) (*Logger, error) {
	cfg = applyDefaultConfig(cfg)

	rot, err := newRotator(cfg.OutputPath, cfg.RotateSizeBytes, cfg.RotateInterval, cfg.CompressRotated)
	if err != nil {
		return nil, err
	}

	return &Logger{
		cfg:     cfg,
		rotator: rot,
	}, nil
}

// Close flushes and closes the underlying file handles.
func (l *Logger) Close() error {
	if l.rotator == nil {
		return nil
	}
	return l.rotator.Close()
}

// Log writes a message at the requested level if it meets the threshold.
func (l *Logger) Log(level Level, format string, args ...interface{}) error {
	if level > l.cfg.Level {
		return nil
	}

	msg := fmt.Sprintf(format, args...)
	parts := []string{time.Now().UTC().Format(time.RFC3339)}
	parts = append(parts, fmt.Sprintf("[%s]", level.String()))

	if l.cfg.AppName != "" {
		parts = append(parts, fmt.Sprintf("app=%s", l.cfg.AppName))
	}

	if l.shouldIncludeSource(level) {
		if src := sourceInfo(); src != "" {
			parts = append(parts, src)
		}
	}

	parts = append(parts, msg)
	line := strings.Join(parts, " ") + "\n"

	_, err := l.rotator.Write([]byte(line))
	return err
}

// Fatal logs a message with LevelFatal and exits the process.
func (l *Logger) Fatal(format string, args ...interface{}) {
	_ = l.Log(LevelFatal, format, args...)
	os.Exit(1)
}

// Error logs a message with LevelError.
func (l *Logger) Error(format string, args ...interface{}) {
	_ = l.Log(LevelError, format, args...)
}

// Warn logs a message with LevelWarn.
func (l *Logger) Warn(format string, args ...interface{}) {
	_ = l.Log(LevelWarn, format, args...)
}

// Info logs a message with LevelInfo.
func (l *Logger) Info(format string, args ...interface{}) {
	_ = l.Log(LevelInfo, format, args...)
}

// Debug logs a message with LevelDebug.
func (l *Logger) Debug(format string, args ...interface{}) {
	_ = l.Log(LevelDebug, format, args...)
}

// Trace logs a message with LevelTrace.
func (l *Logger) Trace(format string, args ...interface{}) {
	_ = l.Log(LevelTrace, format, args...)
}

func (l *Logger) shouldIncludeSource(level Level) bool {
	switch l.cfg.SourceInfoSetting {
	case SourceInfoAlways:
		return true
	case SourceInfoErrorAndBelow:
		return level <= LevelError
	default:
		return false
	}
}

func sourceInfo() string {
	_, file, line, ok := runtime.Caller(3)
	if !ok {
		return ""
	}
	return fmt.Sprintf("file=%s:%d", filepath.Base(file), line)
}
