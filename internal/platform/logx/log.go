// Package logx builds the process logger.
package logx

import (
	// UNUSED: "io"
	"log/slog"
	"os"
)

// New returns a JSON logger with a service attribute.
// Session 1: slog JSON on stdout. Pass the logger into constructors; do not store it in a global.
func New(service string) *slog.Logger {
	var options *slog.HandlerOptions = nil;
	destination := os.Stdout;
	json_parser := slog.NewJSONHandler(destination, options);

	logger := slog.New(json_parser).With("service", service)
	return logger;
}
