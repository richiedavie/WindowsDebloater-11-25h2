package logger

import (
	"fmt"
	"sync"
	"time"

	"windows11-debre/internal/models"
)

const maxEntries = 500

// Logger stores structured activity logs in a thread-safe ring buffer
// and forwards new entries to an optional Wails event emitter.
type Logger struct {
	mu      sync.RWMutex
	entries []models.LogEntry
	emitFn  func(entry models.LogEntry)
}

// New creates a new Logger instance.
func New() *Logger {
	return &Logger{
		entries: make([]models.LogEntry, 0, 128),
	}
}

// SetEmitter attaches a callback (e.g. Wails event emitter) for live log streaming.
func (l *Logger) SetEmitter(fn func(entry models.LogEntry)) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.emitFn = fn
}

func (l *Logger) log(level, source, format string, args ...any) {
	msg := fmt.Sprintf(format, args...)
	entry := models.LogEntry{
		Timestamp: time.Now().Format("15:04:05"),
		Level:     level,
		Source:    source,
		Message:   msg,
	}

	l.mu.Lock()
	if len(l.entries) >= maxEntries {
		copy(l.entries, l.entries[1:])
		l.entries[len(l.entries)-1] = entry
	} else {
		l.entries = append(l.entries, entry)
	}
	fn := l.emitFn
	l.mu.Unlock()

	if fn != nil {
		fn(entry)
	}
}

func (l *Logger) Info(source, format string, args ...any) {
	l.log("INFO", source, format, args...)
}

func (l *Logger) Success(source, format string, args ...any) {
	l.log("SUCCESS", source, format, args...)
}

func (l *Logger) Warn(source, format string, args ...any) {
	l.log("WARN", source, format, args...)
}

func (l *Logger) Error(source, format string, args ...any) {
	l.log("ERROR", source, format, args...)
}

// Entries returns a copy of all stored log entries.
func (l *Logger) Entries() []models.LogEntry {
	l.mu.RLock()
	defer l.mu.RUnlock()
	out := make([]models.LogEntry, len(l.entries))
	copy(out, l.entries)
	return out
}

// Clear removes all stored log entries.
func (l *Logger) Clear() {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.entries = l.entries[:0]
}
