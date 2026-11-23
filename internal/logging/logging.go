// Package logging fournit un logger simple avec gestion de niveaux (INFO, ERROR, DEBUG)
// et support de la sortie fichier.
package logging

import (
	"io"
	"log"
	"os"
)

// Logger gère l'écriture des logs vers stdout/stderr (et un fichier).
type Logger struct {
	verbose  bool
	infoLog  *log.Logger
	errorLog *log.Logger
	debugLog *log.Logger
}

// NewLogger instancie un nouveau Logger.
func NewLogger(verbose bool) (*Logger, error) {
	flags := log.Ldate | log.Ltime | log.Lmsgprefix

	var writer io.Writer = os.Stdout
	var errWriter io.Writer = os.Stderr

	return &Logger{
		verbose:  verbose,
		infoLog:  log.New(writer, "[INFO] ", flags),
		errorLog: log.New(errWriter, "[ERROR] ", flags),
		debugLog: log.New(writer, "[DEBUG] ", flags),
	}, nil
}

// Info écrit un log d'information standard.
func (l *Logger) Info(format string, args ...any) {
	l.infoLog.Printf(format, args...)
}

// Error écrit un log d'erreur sur stderr.
func (l *Logger) Error(format string, args ...any) {
	l.errorLog.Printf(format, args...)
}

// Debug écrit un log de debug uniquement si le mode verbose est actif.
func (l *Logger) Debug(format string, args ...any) {
	if l.verbose {
		l.debugLog.Printf(format, args...)
	}
}
