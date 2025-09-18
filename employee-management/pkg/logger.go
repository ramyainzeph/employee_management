package pkg

import (
    "log"
    "os"
)

// Logger interface for logging operations
type Logger interface {
    Info(format string, args ...interface{})
    Error(format string, args ...interface{})
    Warn(format string, args ...interface{})
    Debug(format string, args ...interface{})
}

type SimpleLogger struct {
    infoLogger  *log.Logger
    errorLogger *log.Logger
    warnLogger  *log.Logger
    debugLogger *log.Logger
}

func NewLogger() Logger {
    return &SimpleLogger{
        infoLogger:  log.New(os.Stdout, "INFO: ", log.Ldate|log.Ltime|log.Lshortfile),
        errorLogger: log.New(os.Stderr, "ERROR: ", log.Ldate|log.Ltime|log.Lshortfile),
        warnLogger:  log.New(os.Stdout, "WARN: ", log.Ldate|log.Ltime|log.Lshortfile),
        debugLogger: log.New(os.Stdout, "DEBUG: ", log.Ldate|log.Ltime|log.Lshortfile),
    }
}

func (l *SimpleLogger) Info(format string, args ...interface{}) {
    l.infoLogger.Printf(format, args...)
}

func (l *SimpleLogger) Error(format string, args ...interface{}) {
    l.errorLogger.Printf(format, args...)
}

func (l *SimpleLogger) Warn(format string, args ...interface{}) {
    l.warnLogger.Printf(format, args...)
}

func (l *SimpleLogger) Debug(format string, args ...interface{}) {
    l.debugLogger.Printf(format, args...)
}