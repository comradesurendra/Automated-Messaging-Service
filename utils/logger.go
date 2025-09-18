package utils

import (
	"fmt"
	"os"
	"time"
)

type LogLevel string

const (
	DEBUG LogLevel = "DEBUG"
	INFO  LogLevel = "INFO"
	WARN  LogLevel = "WARN"
	ERROR LogLevel = "ERROR"
	FATAL LogLevel = "FATAL"
)

type Logger struct {
	component string
}

func NewLogger(component string) *Logger {
	return &Logger{
		component: component,
	}
}

// log writes a formatted log message with timestamp, level, component, and message
func (l *Logger) log(level LogLevel, format string, args ...interface{}) {
	timestamp := time.Now().Format("2006-01-02 15:04:05")
	message := fmt.Sprintf(format, args...)
	logEntry := fmt.Sprintf("[%s] [%s] [%s] %s", timestamp, level, l.component, message)

	// Print to stdout for all levels except FATAL
	if level != FATAL {
		fmt.Println(logEntry)
	} else {
		// For FATAL, print to stderr and exit
		fmt.Fprintln(os.Stderr, logEntry)
	}
}

// Debug logs debug-level messages for detailed troubleshooting information
func (l *Logger) Debug(format string, args ...interface{}) {
	l.log(DEBUG, format, args...)
}

// Info logs informational messages about normal application flow
func (l *Logger) Info(format string, args ...interface{}) {
	l.log(INFO, format, args...)
}

// Warn logs warning messages for potentially problematic situations
func (l *Logger) Warn(format string, args ...interface{}) {
	l.log(WARN, format, args...)
}

// Error logs error messages for error conditions that don't stop execution
func (l *Logger) Error(format string, args ...interface{}) {
	l.log(ERROR, format, args...)
}

// Fatal logs critical error messages and terminates the program
func (l *Logger) Fatal(format string, args ...interface{}) {
	l.log(FATAL, format, args...)
	os.Exit(1)
}

// DatabaseError logs database-specific error messages with consistent formatting
func (l *Logger) DatabaseError(operation string, err error) {
	l.Error("Database operation failed - %s: %v", operation, err)
}

// RedisError logs Redis-specific error messages with consistent formatting
func (l *Logger) RedisError(operation string, err error) {
	l.Error("Redis operation failed - %s: %v", operation, err)
}

// HTTPError logs HTTP request error messages with consistent formatting
func (l *Logger) HTTPError(operation string, err error) {
	l.Error("HTTP operation failed - %s: %v", operation, err)
}

// ServiceStart logs service startup messages with consistent formatting
func (l *Logger) ServiceStart(serviceName string) {
	l.Info("%s service started successfully", serviceName)
}

// ServiceStop logs service shutdown messages with consistent formatting
func (l *Logger) ServiceStop(serviceName string) {
	l.Info("%s service stopped", serviceName)
}

// RequestStart logs incoming HTTP request information
func (l *Logger) RequestStart(method, path string) {
	l.Info("Incoming %s request: %s", method, path)
}

// RequestComplete logs completed HTTP request information with status
func (l *Logger) RequestComplete(method, path string, statusCode int, duration time.Duration) {
	l.Info("Completed %s %s - Status: %d - Duration: %v", method, path, statusCode, duration)
}

// Global logger instances for different components
var (
	// MainLogger for main application logging
	MainLogger = NewLogger("MAIN")
	// ServiceLogger for service layer logging
	ServiceLogger = NewLogger("SERVICE")
	// DataLogger for data access layer logging
	DataLogger = NewLogger("DATA")
	// ConfigLogger for configuration logging
	ConfigLogger = NewLogger("CONFIG")
	// HandlerLogger for HTTP handler logging
	HandlerLogger = NewLogger("HANDLER")
	// MiddlewareLogger for middleware logging
	MiddlewareLogger = NewLogger("MIDDLEWARE")
)
