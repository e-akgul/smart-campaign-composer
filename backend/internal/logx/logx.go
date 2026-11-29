// Package logx builds the JSON loggers used by every service.
//
// String attributes whose key looks like a credential (authorization,
// password, secret, token, api key) are replaced before they are written, so a
// careless log call cannot leak a secret into container logs or exported AI
// session transcripts (D16).
package logx

import (
	"fmt"
	"io"
	"log/slog"
	"regexp"
	"strings"
)

// Redacted replaces the value of a sensitive attribute.
const Redacted = "[REDACTED]"

var sensitiveKey = regexp.MustCompile(`(?i)(^|[_.-])(authorization|password|passwd|secret|token|api[_-]?key)($|[_.-])`)

// New returns a JSON logger that writes to w at the given level and tags every
// record with the service name.
func New(w io.Writer, level, service string) (*slog.Logger, error) {
	lvl, err := ParseLevel(level)
	if err != nil {
		return nil, err
	}
	h := slog.NewJSONHandler(w, &slog.HandlerOptions{Level: lvl, ReplaceAttr: redact})
	return slog.New(h).With("service", service), nil
}

// ParseLevel parses debug, info, warn or error (case-insensitive).
func ParseLevel(s string) (slog.Level, error) {
	switch strings.ToLower(strings.TrimSpace(s)) {
	case "debug":
		return slog.LevelDebug, nil
	case "", "info":
		return slog.LevelInfo, nil
	case "warn", "warning":
		return slog.LevelWarn, nil
	case "error":
		return slog.LevelError, nil
	}
	return 0, fmt.Errorf("invalid LOG_LEVEL %q: want debug, info, warn or error", s)
}

// IsSensitiveKey reports whether an attribute key is treated as a credential.
func IsSensitiveKey(key string) bool {
	return sensitiveKey.MatchString(key)
}

func redact(_ []string, a slog.Attr) slog.Attr {
	switch a.Value.Kind() {
	case slog.KindString, slog.KindAny:
		if IsSensitiveKey(a.Key) {
			return slog.String(a.Key, Redacted)
		}
	}
	return a
}
