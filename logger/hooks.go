package logger

import (
	"os"
	"runtime"
)

// CallerHook adds caller information to log entries
type CallerHook struct {
	SkipFrames int
}

// NewCallerHook creates a new caller hook
func NewCallerHook() *CallerHook {
	return &CallerHook{
		SkipFrames: 8,
	}
}

// Levels returns all levels this hook should fire for
func (hook *CallerHook) Levels() []Level {
	return []Level{DebugLevel, InfoLevel, WarnLevel, ErrorLevel, FatalLevel}
}

// Fire adds caller info to the entry
func (hook *CallerHook) Fire(entry *Entry) error {
	_, file, line, ok := runtime.Caller(hook.SkipFrames)
	if ok {
		entry.Fields["file"] = file
		entry.Fields["line"] = line
	}
	return nil
}

// HostnameHook adds hostname to log entries
type HostnameHook struct {
	hostname string
}

// NewHostnameHook creates a new hostname hook
func NewHostnameHook() *HostnameHook {
	hostname, _ := os.Hostname()
	return &HostnameHook{
		hostname: hostname,
	}
}

// Levels returns all levels this hook should fire for
func (hook *HostnameHook) Levels() []Level {
	return []Level{DebugLevel, InfoLevel, WarnLevel, ErrorLevel, FatalLevel}
}

// Fire adds hostname to the entry
func (hook *HostnameHook) Fire(entry *Entry) error {
	entry.Fields["hostname"] = hook.hostname
	return nil
}

// PIDHook adds process ID to log entries
type PIDHook struct {
	pid int
}

// NewPIDHook creates a new PID hook
func NewPIDHook() *PIDHook {
	return &PIDHook{
		pid: os.Getpid(),
	}
}

// Levels returns all levels this hook should fire for
func (hook *PIDHook) Levels() []Level {
	return []Level{DebugLevel, InfoLevel, WarnLevel, ErrorLevel, FatalLevel}
}

// Fire adds PID to the entry
func (hook *PIDHook) Fire(entry *Entry) error {
	entry.Fields["pid"] = hook.pid
	return nil
}
