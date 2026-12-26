//revive:disable-next-line:package-naming
package log

import (
	"fmt"

	"github.com/akerl/timber/v2/log/levels"
)

const messageField = "msg"

// Logger carries template event fields and allows for logging events
type Logger struct {
	Fields map[string]string
}

// NewLogger returns a logger with a "name" field populated
func NewLogger(name string) Logger {
	return Logger{
		Fields: map[string]string{
			"name": name,
		},
	}
}

// Info logs an event at the INFO level
func (l Logger) Info(fields map[string]string) {
	l.log(levels.LevelInfo, fields)
}

// Debug logs an event at the DEBUG level
func (l Logger) Debug(fields map[string]string) {
	l.log(levels.LevelDebug, fields)
}

// InfoMsg logs an event at the INFO level with a string message
func (l Logger) InfoMsg(msg string) {
	l.Info(map[string]string{messageField: msg})
}

// DebugMsg logs an event at the DEBUG level with a string message
func (l Logger) DebugMsg(msg string) {
	l.Debug(map[string]string{messageField: msg})
}

// InfoMsgf logs an event at the INFO level with a formatted string message
func (l Logger) InfoMsgf(msg string, args ...interface{}) {
	l.Info(map[string]string{messageField: fmt.Sprintf(msg, args...)})
}

// DebugMsgf logs an event at the DEBUG level with a formatted string message
func (l Logger) DebugMsgf(msg string, args ...interface{}) {
	l.Debug(map[string]string{messageField: fmt.Sprintf(msg, args...)})
}

func (l Logger) log(lvl levels.Level, fields map[string]string) {
	globalProcessor.log(lvl, l.Fields, fields)
}
