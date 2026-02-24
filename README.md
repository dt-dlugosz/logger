# Go Logger Package

A robust, multi-instance Go logger with configurable levels, log rotation, and GZIP compression.

## Features

- **6 Logging Levels**: Fatal (0), Error (1), Warn (2), Info (3), Debug (4), Trace (5).
- **Multi-Instance**: Create multiple independent loggers with different configurations.
- **Log Rotation**: Automatic rotation based on file size and/or time interval.
- **Compression**: Optional GZIP compression for archived log files.
- **Metadata**: Automatic UTC timestamps, application names, and configurable file/line information.
- **Thread-Safe**: Safe for concurrent use across multiple goroutines.

## Installation

```bash
go get logger
```

## Usage

### Basic Example

```go
package main

import (
	"logger/logger"
)

func main() {
	// Create a default config for an app named "my-service"
	cfg := logger.DefaultConfig("my-service")
	
	// Initialize the logger
	l, err := logger.New(cfg)
	if err != nil {
		panic(err)
	}
	defer l.Close()

	l.Info("Service started successfully")
	l.Error("An unexpected error occurred: %v", err)
}
```

### Advanced Configuration

You can use `NewConfig` to specify mandatory fields and override optional ones.

```go
cfg := logger.NewConfig(
    "my-service",             // appName (Mandatory)
    logger.LevelDebug,        // level (Mandatory)
    "logs/custom.log",        // outputPath (Mandatory)
    50 * 1024 * 1024,         // rotateSizeBytes (Optional, 0 for default 10MB)
    24 * time.Hour,           // rotateInterval (Optional, 0 for default 24h)
    true,                     // compressRotated (Optional)
    logger.SourceInfoAlways,  // sourceInfo (Optional)
)
```

## Configuration Fields

| Field | Type | Description | Mandatory | Default |
|-------|------|-------------|-----------|---------|
| `AppName` | `string` | Name of the application | Yes | - |
| `Level` | `Level` | Minimum logging level | Yes | `LevelInfo` |
| `OutputPath` | `string` | Path to the log file | Yes | `logs/app.log` |
| `RotateSizeBytes` | `int64` | Max size before rotation | No | `10MB` |
| `RotateInterval` | `Duration`| Max time before rotation | No | `24h` |
| `CompressRotated` | `bool` | Enable GZIP for archives | No | `false` |
| `SourceInfoSetting`| `Enum` | When to include file:line | No | `ErrorAndBelow` |

## Logging Levels

- `LevelFatal` (0): Logs and calls `os.Exit(1)`
- `LevelError` (1)
- `LevelWarn` (2)
- `LevelInfo` (3)
- `LevelDebug` (4)
- `LevelTrace` (5)

## Source Info Granularity

- `SourceInfoNever`: No file/line info.
- `SourceInfoErrorAndBelow`: File/line info for `Error` and `Fatal` levels.
- `SourceInfoAlways`: File/line info for all log levels.
