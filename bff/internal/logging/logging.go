// Package logging configures the BFF logger for Cloud Logging and local text output.
package logging

import (
	"io"
	"log/slog"
	"strings"
)

// ParseLevel maps a LOG_LEVEL value onto a slog level, defaulting to INFO.
func ParseLevel(raw string) slog.Level {
	switch strings.ToUpper(strings.TrimSpace(raw)) {
	case "DEBUG":
		return slog.LevelDebug
	case "WARN", "WARNING":
		return slog.LevelWarn
	case "ERROR":
		return slog.LevelError
	default:
		return slog.LevelInfo
	}
}

// New returns a logger writing to w.
//
// On Cloud Run (cloudRun) entries are JSON objects keyed with the fields Cloud
// Logging understands (timestamp, severity, message); otherwise slog's text
// handler is used for readable local output.
func New(w io.Writer, level slog.Level, cloudRun bool) *slog.Logger {
	options := &slog.HandlerOptions{Level: level}
	if !cloudRun {
		return slog.New(slog.NewTextHandler(w, options))
	}

	options.ReplaceAttr = cloudLoggingAttr
	return slog.New(slog.NewJSONHandler(w, options))
}

// cloudLoggingAttr renames the top level slog attributes to the Cloud Logging
// entry fields and maps levels onto Cloud Logging severities.
func cloudLoggingAttr(groups []string, attr slog.Attr) slog.Attr {
	if len(groups) > 0 {
		return attr
	}

	switch attr.Key {
	case slog.TimeKey:
		attr.Key = "timestamp"
	case slog.LevelKey:
		attr.Key = "severity"
		if level, ok := attr.Value.Any().(slog.Level); ok {
			attr.Value = slog.StringValue(severity(level))
		}
	case slog.MessageKey:
		attr.Key = "message"
	}

	return attr
}

func severity(level slog.Level) string {
	switch {
	case level >= slog.LevelError:
		return "ERROR"
	case level >= slog.LevelWarn:
		return "WARNING"
	case level >= slog.LevelInfo:
		return "INFO"
	default:
		return "DEBUG"
	}
}
