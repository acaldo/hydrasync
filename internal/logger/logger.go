package logger

import (
	"os"

	"github.com/go-logr/logr"
	"github.com/go-logr/stdr"
	stdlog "log"
)

var log logr.Logger

// Init initializes the global logger
// verbosity: 0 = info, 1 = debug, 2+ = trace
func Init(verbosity int) {
	stdr.SetVerbosity(verbosity)
	log = stdr.New(stdlog.New(os.Stdout, "", stdlog.LstdFlags))
}

// Get returns the global logger
func Get() logr.Logger {
	if log.GetSink() == nil {
		Init(0) // Default verbosity
	}
	return log
}

// WithName returns a logger with a name (to identify component)
func WithName(name string) logr.Logger {
	return Get().WithName(name)
}

// WithValues returns a logger with additional values
func WithValues(keysAndValues ...interface{}) logr.Logger {
	return Get().WithValues(keysAndValues...)
}
