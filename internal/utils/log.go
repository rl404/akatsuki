package utils

import (
	"github.com/rl404/fairy/log"
	"github.com/rl404/fairy/log/chain"
	"github.com/rl404/fairy/log/nop"
	"github.com/rl404/fairy/log/zerolog"
)

// LogLevel is level of log that will be printed.
// Will print level that is higher than your
// chosen one.
type LogLevel int8

// Available log level.
const (
	TraceLevel LogLevel = iota - 1
	DebugLevel
	InfoLevel
	WarnLevel
	ErrorLevel
	FatalLevel
	PanicLevel
	Disabled
)

var l log.Logger = zerolog.New(zerolog.LogLevel(TraceLevel), false, true)
var ls []log.Logger = []log.Logger{l}

// InitLog to init global logger.
func InitLog(lvl LogLevel, json, color bool) {
	l = zerolog.New(zerolog.LogLevel(lvl), json, color)
	ls = []log.Logger{l}
}

// AddLog to add logger chain.
func AddLog(l1 log.Logger) {
	l = chain.New(l, l1)
	ls = append(ls, l1)
}

// GetLogger to get logger.
func GetLogger(i ...int) log.Logger {
	if len(i) > 0 {
		if i[0] < 0 || len(ls) <= i[0] {
			return nop.New()
		}
		return ls[i[0]]
	}
	return l
}

// Log to log with custom field.
func Log(field map[string]interface{}) {
	GetLogger().Log(field)
}

// Info to log info.
func Info(str string, args ...interface{}) {
	GetLogger().Info(str, args...)
}

// Debug to log debug.
func Debug(str string, args ...interface{}) {
	GetLogger().Debug(str, args...)
}

// Error to print error.
func Error(str string, args ...interface{}) {
	GetLogger().Error(str, args...)
}
