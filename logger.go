package logger

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

const (
	reset  = "\033[0m"
	bold   = "\033[1m"
	red    = "\033[31m"
	green  = "\033[32m"
	yellow = "\033[33m"
	cyan   = "\033[36m"
	white  = "\033[37m"
)

var (
	pid  = os.Getpid()
	mu   sync.Mutex
	name = resolve()

	Invoke = func(severity, reason string) {}
)

func resolve() string {
	namespace := strings.ToUpper(os.Getenv("NAMESPACE"))

	app := "app"
	if exe, err := os.Executable(); err == nil {
		raw := strings.TrimSuffix(filepath.Base(exe), filepath.Ext(exe))
		if raw != "" {
			app = strings.ToUpper(raw[:1]) + strings.ToLower(raw[1:])
		}
	}

	if namespace == "" {
		return app
	}
	return namespace + " " + app
}

type Logger struct {
	context string
}

func New(context string) *Logger {
	return &Logger{context: context}
}

func (l *Logger) write(level, color, format string, args ...any) {
	now := time.Now().Format("02/01/2006, 03:04:05 PM")
	message := fmt.Sprintf(format, args...)

	header := color + "[" + bold + name + reset + color + "]" + color
	timestamp := white + now + reset
	severity := color + fmt.Sprintf("%-5s", level) + reset
	context := yellow + "[" + l.context + "]" + reset

	mu.Lock()
	fmt.Fprintf(os.Stdout, "%s %d  - %s    %s %s %s%s%s\n",
		header, pid, timestamp, severity, context, color, message, reset)
	mu.Unlock()
}

func (l *Logger) Log(format string, args ...any) {
	l.write("LOG", green, format, args...)
}

func (l *Logger) Verbose(format string, args ...any) {
	l.write("LOG", cyan, format, args...)
}

func (l *Logger) Warn(format string, args ...any) {
	l.write("WARN", yellow, format, args...)
}

func (l *Logger) Error(format string, args ...any) {
	l.write("ERROR", red, format, args...)
}

func (l *Logger) WarnAlert(format string, args ...any) {
	l.write("WARN", yellow, format, args...)
	Invoke("Warn", fmt.Sprintf(format, args...))
}

func (l *Logger) ErrorAlert(format string, args ...any) {
	l.write("ERROR", red, format, args...)
	Invoke("Error", fmt.Sprintf(format, args...))
}

func (l *Logger) Fatal(format string, args ...any) {
	l.write("FATAL", red, format, args...)
	Invoke("Fatal", fmt.Sprintf(format, args...))
	os.Exit(1)
}
