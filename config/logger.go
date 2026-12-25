package config

import (
	"io"
	"log"
	"os"
)

// Logger writes leveled messages. Use only this logger in the project.
type Logger struct {
	debug   *log.Logger
	info    *log.Logger
	warning *log.Logger
	err     *log.Logger
}

// NewLogger creates a Logger that writes to out, tagging each line with prefix.
func NewLogger(out io.Writer, prefix string) *Logger {
	flags := log.Ldate | log.Ltime
	tag := prefix + ": "
	return &Logger{
		debug:   log.New(out, "DEBUG "+tag, flags),
		info:    log.New(out, "INFO "+tag, flags),
		warning: log.New(out, "WARNING "+tag, flags),
		err:     log.New(out, "ERROR "+tag, flags),
	}
}

// GetLogger returns a Logger that writes to stdout.
func GetLogger(prefix string) *Logger {
	return NewLogger(os.Stdout, prefix)
}

func (l *Logger) Debugf(format string, v ...any) { l.debug.Printf(format, v...) }
func (l *Logger) Infof(format string, v ...any)  { l.info.Printf(format, v...) }
func (l *Logger) Warnf(format string, v ...any)  { l.warning.Printf(format, v...) }
func (l *Logger) Errorf(format string, v ...any) { l.err.Printf(format, v...) }
