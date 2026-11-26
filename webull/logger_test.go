package webull

import (
	"bytes"
	"encoding/json"
	"errors"
	"strings"
	"testing"
)

// ---------------------------------------------------------------------------
// LogLevel tests
// ---------------------------------------------------------------------------

func TestLogLevel_String(t *testing.T) {
	tests := []struct {
		level    LogLevel
		expected string
	}{
		{LogLevelDebug, "DEBUG"},
		{LogLevelInfo, "INFO"},
		{LogLevelWarn, "WARN"},
		{LogLevelError, "ERROR"},
		{LogLevel(99), "LEVEL(99)"},
	}
	for _, tt := range tests {
		if got := tt.level.String(); got != tt.expected {
			t.Errorf("LogLevel(%d).String() = %q, want %q", tt.level, got, tt.expected)
		}
	}
}

// ---------------------------------------------------------------------------
// SlogLogger tests
// ---------------------------------------------------------------------------

func TestSlogLogger_Debug(t *testing.T) {
	var buf bytes.Buffer
	logger := NewLoggerWithWriter("test", &buf, LogLevelDebug)

	logger.Debug("hello", "key", "value")

	assertLogContains(t, buf.String(), "hello", "DEBUG")
}

func TestSlogLogger_Info(t *testing.T) {
	var buf bytes.Buffer
	logger := NewLoggerWithWriter("test", &buf, LogLevelInfo)

	logger.Info("server started", "port", 8080)

	assertLogContains(t, buf.String(), "server started", "INFO")
}

func TestSlogLogger_Warn(t *testing.T) {
	var buf bytes.Buffer
	logger := NewLoggerWithWriter("test", &buf, LogLevelWarn)

	logger.Warn("slow query", "duration_ms", 500)

	assertLogContains(t, buf.String(), "slow query", "WARN")
}

func TestSlogLogger_Error(t *testing.T) {
	var buf bytes.Buffer
	logger := NewLoggerWithWriter("test", &buf, LogLevelError)

	logger.Error("connection failed", "host", "db.example.com")

	assertLogContains(t, buf.String(), "connection failed", "ERROR")
}

func TestSlogLogger_ErrorErr(t *testing.T) {
	var buf bytes.Buffer
	logger := NewLoggerWithWriter("test", &buf, LogLevelError)

	logger.ErrorErr("operation failed", errors.New("timeout"), "op", "read")

	output := buf.String()
	assertLogContains(t, output, "operation failed", "ERROR")
	if !strings.Contains(output, "timeout") {
		t.Errorf("expected output to contain error message 'timeout', got: %s", output)
	}
}

func TestSlogLogger_LevelFiltering(t *testing.T) {
	var buf bytes.Buffer
	logger := NewLoggerWithWriter("test", &buf, LogLevelWarn)

	logger.Debug("should not appear")
	logger.Info("should not appear")
	logger.Warn("visible warning")

	output := buf.String()
	if strings.Contains(output, "should not appear") {
		t.Errorf("messages below threshold should be filtered, got: %s", output)
	}
	if !strings.Contains(output, "visible warning") {
		t.Errorf("messages at threshold should appear, got: %s", output)
	}
}

func TestSlogLogger_IsDebugEnabled(t *testing.T) {
	debugLogger := NewLoggerWithWriter("test", &bytes.Buffer{}, LogLevelDebug)
	infoLogger := NewLoggerWithWriter("test", &bytes.Buffer{}, LogLevelInfo)

	if !debugLogger.IsDebugEnabled() {
		t.Error("IsDebugEnabled should return true for debug-level logger")
	}
	if infoLogger.IsDebugEnabled() {
		t.Error("IsDebugEnabled should return false for info-level logger")
	}
}

func TestSlogLogger_SetLevel(t *testing.T) {
	logger := NewLoggerWithWriter("test", &bytes.Buffer{}, LogLevelInfo)

	if logger.IsDebugEnabled() {
		t.Error("should not be debug-enabled at INFO level")
	}

	logger.SetLevel(LogLevelDebug)

	if !logger.IsDebugEnabled() {
		t.Error("should be debug-enabled after SetLevel(Debug)")
	}
}

func TestSlogLogger_JSONOutput(t *testing.T) {
	var buf bytes.Buffer
	logger := NewLoggerWithWriter("myapp", &buf, LogLevelInfo)

	logger.Info("test message", "count", 42)

	var entry map[string]any
	if err := json.Unmarshal(buf.Bytes(), &entry); err != nil {
		t.Fatalf("output is not valid JSON: %v\noutput: %s", err, buf.String())
	}
	if entry["msg"] != "test message" {
		t.Errorf("expected msg='test message', got %v", entry["msg"])
	}
	if entry["logger"] != "myapp" {
		t.Errorf("expected logger='myapp', got %v", entry["logger"])
	}
	if entry["count"] != float64(42) {
		t.Errorf("expected count=42, got %v", entry["count"])
	}
}

// ---------------------------------------------------------------------------
// NopLogger tests
// ---------------------------------------------------------------------------

func TestNopLogger(t *testing.T) {
	logger := NopLogger()

	// Should not panic
	logger.Debug("msg")
	logger.Info("msg")
	logger.Warn("msg")
	logger.Error("msg")

	if logger.IsDebugEnabled() {
		t.Error("NopLogger.IsDebugEnabled() should return false")
	}
}

// ---------------------------------------------------------------------------
// Custom Logger injection tests
// ---------------------------------------------------------------------------

// testLogger is a minimal Logger implementation for testing injection.
type testLogger struct {
	messages []string
}

func (l *testLogger) Debug(msg string, _ ...any) { l.messages = append(l.messages, "DEBUG:"+msg) }
func (l *testLogger) Info(msg string, _ ...any)  { l.messages = append(l.messages, "INFO:"+msg) }
func (l *testLogger) Warn(msg string, _ ...any)  { l.messages = append(l.messages, "WARN:"+msg) }
func (l *testLogger) Error(msg string, _ ...any) { l.messages = append(l.messages, "ERROR:"+msg) }
func (l *testLogger) IsDebugEnabled() bool       { return true }

func TestCustomLogger_Injection(t *testing.T) {
	custom := &testLogger{}

	// Verify it satisfies the Logger interface
	var _ Logger = custom

	// Verify it can be wrapped with asLoggerWithError
	lwe := asLoggerWithError(custom)
	lwe.ErrorErr("something failed", errors.New("oops"), "key", "val")

	if len(custom.messages) != 1 {
		t.Fatalf("expected 1 message, got %d", len(custom.messages))
	}
	if !strings.HasPrefix(custom.messages[0], "ERROR:") {
		t.Errorf("expected ERROR prefix, got: %s", custom.messages[0])
	}
}

// testLoggerWithError implements LoggerWithError directly.
type testLoggerWithError struct {
	testLogger
	errorErrCalled bool
}

func (l *testLoggerWithError) ErrorErr(msg string, err error, args ...any) {
	l.errorErrCalled = true
	l.messages = append(l.messages, "ERRORERR:"+msg+":"+err.Error())
}

func TestCustomLoggerWithError_DirectCall(t *testing.T) {
	custom := &testLoggerWithError{}

	// Verify it satisfies LoggerWithError
	var _ LoggerWithError = custom

	lwe := asLoggerWithError(custom)
	lwe.ErrorErr("fail", errors.New("bad"))

	if !custom.errorErrCalled {
		t.Error("expected ErrorErr to be called directly on LoggerWithError impl")
	}
	if len(custom.messages) != 1 || !strings.Contains(custom.messages[0], "bad") {
		t.Errorf("unexpected messages: %v", custom.messages)
	}
}

func TestWithLogger_AcceptsInterface(t *testing.T) {
	custom := &testLogger{}

	// This should compile and not panic
	client := NewClient("key", "secret", RegionUS, WithLogger(custom))

	if client == nil {
		t.Fatal("expected non-nil client")
	}
}

// ---------------------------------------------------------------------------
// GetLogger tests
// ---------------------------------------------------------------------------

func TestGetLogger_ReturnsSameInstance(t *testing.T) {
	l1 := GetLogger("test-same")
	l2 := GetLogger("test-same")

	if l1 != l2 {
		t.Error("GetLogger should return the same instance for the same name")
	}
}

func TestGetLogger_DifferentNames(t *testing.T) {
	l1 := GetLogger("logger-a")
	l2 := GetLogger("logger-b")

	if l1 == l2 {
		t.Error("GetLogger should return different instances for different names")
	}
}

// ---------------------------------------------------------------------------
// Helpers
// ---------------------------------------------------------------------------

func assertLogContains(t *testing.T, output, msg, level string) {
	t.Helper()
	if !strings.Contains(output, msg) {
		t.Errorf("expected output to contain %q, got: %s", msg, output)
	}
	if !strings.Contains(output, level) {
		t.Errorf("expected output to contain level %q, got: %s", level, output)
	}
}
