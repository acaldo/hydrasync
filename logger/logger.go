package logger

import (
	"os"

	"github.com/go-logr/logr"
	"github.com/go-logr/stdr"
	stdlog "log"
)

var log logr.Logger

// Init inicializa el logger global
// verbosity: 0 = info, 1 = debug, 2+ = trace
func Init(verbosity int) {
	stdr.SetVerbosity(verbosity)
	log = stdr.New(stdlog.New(os.Stdout, "", stdlog.LstdFlags))
}

// Get retorna el logger global
func Get() logr.Logger {
	if log.GetSink() == nil {
		Init(0) // Default verbosity
	}
	return log
}

// WithName retorna un logger con nombre (para identificar componente)
func WithName(name string) logr.Logger {
	return Get().WithName(name)
}

// WithValues retorna un logger con valores adicionales
func WithValues(keysAndValues ...interface{}) logr.Logger {
	return Get().WithValues(keysAndValues...)
}
