// Package logx builds the JSON loggers used by every service.
//
// Before a record is written:
//   - attributes whose key names a credential (authorization, password,
//     secret, token, or an api, hmac, signing or private key) are replaced with
//     [REDACTED];
//   - attributes whose key names personal data (email, phone, msisdn, e164,
//     recipient), or that sit in a group with such a name, are masked: an
//     e-mail address keeps its first letter and its domain, a phone number its
//     last two digits (R36e).
//
// Matching is by key, so a careless log call cannot leak a secret or a
// recipient into container logs or exported AI session transcripts (D16).
// Free text, such as an error message, is not inspected: never put personal
// data there.
package logx

import (
	"fmt"
	"io"
	"log/slog"
	"regexp"
	"runtime"
	"strings"
	"unicode/utf8"

	"scc/internal/textx"
)

// Redacted replaces the value of a sensitive attribute.
const Redacted = "[REDACTED]"

var (
	credentialKey = regexp.MustCompile(`(?i)(^|[_.-])(authorization|password|passwd|secret|token|(api|hmac|signing|private)[_-]?key)($|[_.-])`)
	personalKey   = regexp.MustCompile(`(?i)(^|[_.-])(e[_-]?mail|phone|msisdn|e164|recipient)($|[_.-])`)
)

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
	switch textx.LowerASCII(strings.TrimSpace(s)) {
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
	return credentialKey.MatchString(key)
}

// IsPersonalKey reports whether an attribute key is treated as personal data.
func IsPersonalKey(key string) bool {
	return personalKey.MatchString(key)
}

func redact(groups []string, a slog.Attr) slog.Attr {
	kind := a.Value.Kind()
	if kind == slog.KindBool || kind == slog.KindGroup {
		return a // flags such as anthropic_api_key_set, and groups (their attributes come one by one)
	}
	if IsSensitiveKey(a.Key) && (kind == slog.KindString || kind == slog.KindAny) {
		return slog.String(a.Key, Redacted)
	}
	personal := IsPersonalKey(a.Key)
	for _, g := range groups {
		personal = personal || IsPersonalKey(g)
	}
	if !personal {
		return a
	}
	if kind == slog.KindAny {
		return slog.String(a.Key, Redacted) // a struct or a list: nothing safe to keep
	}
	return slog.String(a.Key, MaskPersonal(a.Value.String()))
}

// MaskPersonal masks an e-mail address or a phone number for a log line. Any
// other value is replaced with [REDACTED].
func MaskPersonal(s string) string {
	if at := strings.LastIndexByte(s, '@'); at > 0 {
		first, _ := utf8.DecodeRuneInString(s)
		return string(first) + "***" + s[at:]
	}
	digits := 0
	for _, r := range s {
		switch {
		case r >= '0' && r <= '9':
			digits++
		case !strings.ContainsRune("+ -()", r):
			return Redacted // not a phone number
		}
	}
	if digits < 4 {
		return Redacted
	}
	var b strings.Builder
	seen := 0
	for _, r := range s {
		if r >= '0' && r <= '9' {
			seen++
			if seen <= digits-2 {
				b.WriteByte('*')
				continue
			}
		}
		b.WriteRune(r)
	}
	return b.String()
}

// PanicValue is what a log line says of a recovered panic. A panic value is
// free text that may carry anything (an address in an error message), so
// only a runtime error's own message, which holds no data, is logged as it
// is; any other value by its type (review A #17). The stack says where.
func PanicValue(r any) string {
	if e, ok := r.(runtime.Error); ok {
		return e.Error()
	}
	return fmt.Sprintf("%T", r)
}
