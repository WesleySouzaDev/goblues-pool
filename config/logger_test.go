package config

import (
	"bytes"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestLogger_Levels(t *testing.T) {
	tests := []struct {
		name  string
		log   func(*Logger)
		level string
	}{
		{"debug", func(l *Logger) { l.Debugf("hello %d", 1) }, "DEBUG"},
		{"info", func(l *Logger) { l.Infof("hello %d", 1) }, "INFO"},
		{"warning", func(l *Logger) { l.Warnf("hello %d", 1) }, "WARNING"},
		{"error", func(l *Logger) { l.Errorf("hello %d", 1) }, "ERROR"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var buf bytes.Buffer
			tt.log(NewLogger(&buf, "test"))

			out := buf.String()
			assert.Contains(t, out, tt.level+" test: ")
			assert.Contains(t, out, "hello 1")
		})
	}
}

func TestGetLogger(t *testing.T) {
	assert.NotNil(t, GetLogger("main"))
}
