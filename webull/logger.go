package webull

import (
	"fmt"
	"io"
	"log/slog"
	"os"
	"sync"
	"time"
)

// LogLevel represents the severity of a log message.
type LogLevel int

const (
	// LogLevelDebug is for debugging information.
	LogLevelDebug LogLevel = -4
	// LogLevelInfo is for general operational information.
	LogLevelInfo LogLevel = 0
	// LogLevelWarn is for warning messages.
	LogLevelWarn LogLevel = 4
	// LogLevelError is for error messages.
	LogLevelError LogLevel = 8
)

// String returns the string representation of the log level.
func (l LogLevel) String() string {
	switch l {
	case LogLevelDebug:
		return "DEBUG"
	case LogLevelInfo:
		return "INFO"
	case LogLevelWarn:
		return "WARN"
	case LogLevelError:
		return "ERROR"
	default:
		return fmt.Sprintf("LEVEL(%d)", l)
	}
}

// Logger is the logging interface for the SDK.
// It is intentionally minimal so that callers can easily adapt
// their own logging framework (zap, logrus, zerolog, etc.).
// The args follow slog convention: alternating key-value pairs.
type Logger interface {
	Debug(msg string, args ...any)
	Info(msg string, args ...any)
	Warn(msg string, args ...any)
	Error(msg string, args ...any)
	// IsDebugEnabled reports whether Debug-level output is enabled.
	// Implementations can return true unconditionally if unsure.
	IsDebugEnabled() bool
}

// LoggerWithError extends Logger with a convenience method for logging
// errors alongside structured fields. SDK code uses this when available;
// otherwise it falls back to Error with "error" key-value.
type LoggerWithError interface {
	Logger
	ErrorErr(msg string, err error, args ...any)
}

// loggerAdapter wraps a Logger and provides the ErrorErr fallback.
type loggerAdapter struct {
	Logger
}

func (a *loggerAdapter) ErrorErr(msg string, err error, args ...any) {
	a.Error(msg, append(args, "error", err)...)
}

// asLoggerWithError converts a Logger to LoggerWithError.
func asLoggerWithError(l Logger) LoggerWithError {
	if lwe, ok := l.(LoggerWithError); ok {
		return lwe
	}
	return &loggerAdapter{Logger: l}
}

// ---------------------------------------------------------------------------
// SlogLogger — default implementation backed by log/slog
// ---------------------------------------------------------------------------

// SlogLogger wraps slog.Logger to implement Logger (and LoggerWithError).
type SlogLogger struct {
	logger   *slog.Logger
	levelVar *slog.LevelVar
}

// NewLogger creates a logger writing JSON to stderr at INFO level.
func NewLogger(name string) *SlogLogger {
	return NewLoggerWithWriter(name, os.Stderr, LogLevelInfo)
}

// NewLoggerWithLevel creates a logger writing to stderr at the given level.
func NewLoggerWithLevel(name string, level LogLevel) *SlogLogger {
	return NewLoggerWithWriter(name, os.Stderr, level)
}

// NewLoggerWithWriter creates a logger writing JSON to w at the given level.
func NewLoggerWithWriter(name string, w io.Writer, level LogLevel) *SlogLogger {
	// Use a LevelVar so SetLevel can change the effective level at runtime;
	// the underlying handler reads the level dynamically on every record.
	levelVar := new(slog.LevelVar)
	levelVar.Set(slog.Level(level))

	opts := &slog.HandlerOptions{
		Level: levelVar,
		ReplaceAttr: func(_ []string, a slog.Attr) slog.Attr {
			if a.Key == slog.TimeKey {
				if t, ok := a.Value.Any().(time.Time); ok {
					a.Value = slog.StringValue(t.Format("2006-01-02T15:04:05.000Z07:00"))
				}
			}
			if a.Key == slog.LevelKey {
				if lv, ok := a.Value.Any().(slog.Level); ok {
					a.Value = slog.StringValue(LogLevel(lv).String())
				}
			}
			return a
		},
	}
	handler := slog.NewJSONHandler(w, opts)
	logger := slog.New(handler).With("logger", name)
	return &SlogLogger{logger: logger, levelVar: levelVar}
}

func (l *SlogLogger) Debug(msg string, args ...any) { l.logger.Debug(msg, args...) } // #nosec G706 -- structured slog output; the handler quotes values
func (l *SlogLogger) Info(msg string, args ...any)  { l.logger.Info(msg, args...) }  // #nosec G706 -- structured slog output; the handler quotes values
func (l *SlogLogger) Warn(msg string, args ...any)  { l.logger.Warn(msg, args...) }  // #nosec G706 -- structured slog output; the handler quotes values
func (l *SlogLogger) Error(msg string, args ...any) { l.logger.Error(msg, args...) } // #nosec G706 -- structured slog output; the handler quotes values

// ErrorErr logs an error-level message with the error as a structured field.
func (l *SlogLogger) ErrorErr(msg string, err error, args ...any) {
	l.logger.Error(msg, append(args, "error", err)...)
}

// IsDebugEnabled reports whether debug logging is enabled.
func (l *SlogLogger) IsDebugEnabled() bool {
	return l.levelVar.Level() <= slog.Level(LogLevelDebug)
}

// SetLevel changes the log level at runtime. It takes effect immediately on
// the underlying slog handler (slog.LevelVar is safe for concurrent use).
func (l *SlogLogger) SetLevel(level LogLevel) {
	l.levelVar.Set(slog.Level(level))
}

// SlogHandler returns the underlying slog.Logger for advanced use cases.
func (l *SlogLogger) SlogHandler() *slog.Logger {
	return l.logger
}

// ---------------------------------------------------------------------------
// NopLogger — discards all output
// ---------------------------------------------------------------------------

// NopLogger returns a Logger that discards all output.
func NopLogger() Logger {
	return &nopLogger{}
}

type nopLogger struct{}

func (nopLogger) Debug(string, ...any) {}
func (nopLogger) Info(string, ...any)  {}
func (nopLogger) Warn(string, ...any)  {}
func (nopLogger) Error(string, ...any) {}
func (nopLogger) IsDebugEnabled() bool { return false }

// ---------------------------------------------------------------------------
// GetLogger — simple named-logger registry
// ---------------------------------------------------------------------------

var (
	defaultLoggerInstance *SlogLogger
	loggerRegistry        = make(map[string]LoggerWithError)
	loggerMu              sync.RWMutex
)

func init() {
	// Internal named loggers default to WARN so the SDK stays quiet during
	// normal operation but still surfaces warnings (e.g. disabled TLS
	// verification) and errors. Raise verbosity via WithLogLevel / WithLogger.
	defaultLoggerInstance = NewLoggerWithWriter("webull-sdk", os.Stderr, LogLevelWarn)
}

// GetLogger returns a named logger. If none has been registered for that name,
// a new SlogLogger is created at WARN level writing to stderr. This keeps the
// SDK quiet by default while preserving warnings and errors.
func GetLogger(name string) LoggerWithError {
	loggerMu.RLock()
	if l, ok := loggerRegistry[name]; ok {
		loggerMu.RUnlock()
		return l
	}
	loggerMu.RUnlock()

	loggerMu.Lock()
	defer loggerMu.Unlock()
	if l, ok := loggerRegistry[name]; ok {
		return l
	}
	l := NewLoggerWithWriter(name, os.Stderr, LogLevelWarn)
	loggerRegistry[name] = l
	return l
}
