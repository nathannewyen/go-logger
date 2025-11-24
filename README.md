# go-logger

A structured logging library for Go with multiple formatters, writers, and hooks.

## Features

- Multiple log levels (Debug, Info, Warn, Error, Fatal)
- Structured logging with fields
- Text and JSON formatters
- Console, file, and rotating file writers
- Multi-writer support
- Extensible hooks system
- Context-based logging
- Colored console output

## Installation

```bash
go get github.com/nathannewyen/go-logger
```

## Usage

### Basic Logging

```go
import "github.com/nathannewyen/go-logger/logger"

// Use global logger
logger.Info("Application started")
logger.Debug("Debug message")
logger.Warn("Warning message")
logger.Error("Error occurred")
```

### Structured Logging

```go
// Single field
logger.WithField("user_id", 123).Info("User action")

// Multiple fields
logger.WithFields(map[string]interface{}{
    "request_id": "abc-123",
    "method":     "POST",
    "path":       "/api/users",
}).Info("Request received")
```

### Custom Logger

```go
log := logger.New()
log.SetLevel(logger.DebugLevel)
log.SetFormatter(logger.NewJSONFormatter())
log.Info("Custom logger")
```

### Formatters

```go
// Text formatter (default)
textFmt := logger.NewTextFormatter()
textFmt.DisableColors = true

// JSON formatter
jsonFmt := logger.NewJSONFormatter()
jsonFmt.PrettyPrint = true
```

### Writers

```go
// Console (default)
consoleWriter := logger.NewConsoleWriter()

// File
fileWriter, _ := logger.NewFileWriter("/var/log/app.log")

// Rotating file (10MB max, 7 days retention)
rotatingWriter, _ := logger.NewRotatingFileWriter("/var/log/app.log", 10*1024*1024, 7)

// Multiple outputs
multiWriter := logger.NewMultiWriter(consoleWriter, fileWriter)
```

### Hooks

```go
log := logger.New()

// Add caller info
callerHook := logger.NewCallerHook()

// Add hostname
hostnameHook := logger.NewHostnameHook()

// Add process ID
pidHook := logger.NewPIDHook()
```

### Context Logging

```go
// Attach logger to context
ctx := log.WithContext(context.Background())

// Retrieve and use
logger.FromContext(ctx).Info("Context log")
logger.ContextInfo(ctx, "Shorthand")
```

## Log Levels

| Level | Description |
|-------|-------------|
| Debug | Detailed debugging info |
| Info  | General operational info |
| Warn  | Warning messages |
| Error | Error messages |
| Fatal | Fatal errors (calls os.Exit) |

## License

MIT
