package jsonx

import (
	"slices"
	"strings"
	"unicode/utf16"
	"unicode/utf8"
)

// Fragment is a piece of text of one field, decoded.
type Fragment struct {
	Field string
	Text  string
}

// FieldStream follows a JSON object that arrives in pieces (a streamed LLM
// answer) and returns the decoded text of the named top-level string fields
// as soon as it is known: escapes, \uXXXX sequences and surrogate pairs split
// across pieces are held until complete. It only feeds a preview; the full
// text is validated again at the end (R7c, Y12).
type FieldStream struct {
	follow []string
	seen   []string

	state   fsState
	depth   int  // nesting inside a skipped value
	inStr   bool // inside a string of a skipped value
	escape  int  // 0 none; 1 after '\'; 2-5 reading \uXXXX digits
	code    rune // the \u digits read so far
	high    rune // a high surrogate waiting for its pair
	key     strings.Builder
	field   string // the followed field being read, or ""
	cur     strings.Builder
	out     []Fragment
	broken  bool
	literal bool // inside a number or true/false/null of a skipped value
	// needMember is set after ',': a member must follow, not '}'.
	needMember bool
}

type fsState int

const (
	fsStart    fsState = iota // before '{'
	fsKeyOrEnd                // after '{' or ','
	fsKey                     // inside a key
	fsColon                   // after a key
	fsValue                   // after ':'
	fsString                  // inside a top-level string value
	fsSkip                    // inside another top-level value
	fsAfter                   // after a value: ',' or '}'
	fsDone                    // after the closing '}'
)

// NewFieldStream follows the given fields.
func NewFieldStream(fields ...string) *FieldStream {
	return &FieldStream{follow: fields}
}

// Broken reports whether the text stopped being a JSON object (for example a
// markdown fence or text after the object); nothing more is returned then.
func (s *FieldStream) Broken() bool { return s.broken }

// Write consumes the next piece and returns the new fragments.
func (s *FieldStream) Write(delta string) []Fragment {
	s.out = s.out[:0]
	for i := 0; i < len(delta) && !s.broken; {
		r, size := utf8.DecodeRuneInString(delta[i:])
		s.step(r)
		i += size
	}
	s.flush()
	if s.broken {
		return nil
	}
	return slices.Clone(s.out)
}

func (s *FieldStream) fail() { s.broken = true }

func isSpace(r rune) bool { return r == ' ' || r == '\t' || r == '\n' || r == '\r' }

// flush emits the text gathered for the current field.
func (s *FieldStream) flush() {
	if s.field != "" && s.cur.Len() > 0 {
		s.out = append(s.out, Fragment{Field: s.field, Text: s.cur.String()})
		s.cur.Reset()
	}
}

func (s *FieldStream) step(r rune) {
	switch s.state {
	case fsStart:
		switch {
		case isSpace(r):
		case r == '{':
			s.state = fsKeyOrEnd
		default:
			s.fail()
		}
	case fsKeyOrEnd:
		switch {
		case isSpace(r):
		case r == '"':
			s.key.Reset()
			s.needMember = false
			s.state = fsKey
		case r == '}' && !s.needMember:
			s.state = fsDone
		default:
			s.fail()
		}
	case fsKey:
		if s.readString(r, &s.key) {
			s.state = fsColon
		}
	case fsColon:
		switch {
		case isSpace(r):
		case r == ':':
			s.state = fsValue
		default:
			s.fail()
		}
	case fsValue:
		s.startValue(r)
	case fsString:
		if s.readString(r, &s.cur) {
			s.flush()
			s.field = ""
			s.state = fsAfter
		}
	case fsSkip:
		s.skip(r)
	case fsAfter:
		switch {
		case isSpace(r):
		case r == ',':
			s.needMember = true
			s.state = fsKeyOrEnd
		case r == '}':
			s.state = fsDone
		default:
			s.fail()
		}
	case fsDone:
		if !isSpace(r) {
			s.fail()
		}
	}
}

// startValue begins the value of the current key.
func (s *FieldStream) startValue(r rune) {
	if isSpace(r) {
		return
	}
	key := s.key.String()
	followed := slices.Contains(s.follow, key)
	if followed && slices.Contains(s.seen, key) {
		s.fail() // a duplicate key would make the preview lie
		return
	}
	s.seen = append(s.seen, key)
	if followed {
		if r != '"' {
			s.fail()
			return
		}
		s.field = key
		s.state = fsString
		return
	}
	s.state = fsSkip
	s.depth, s.inStr, s.literal = 0, false, false
	s.skip(r)
}

// skip walks over a value nobody follows, keeping track of nesting and of
// strings, whose content may hold braces.
func (s *FieldStream) skip(r rune) {
	if s.inStr {
		var sink strings.Builder
		if s.readString(r, &sink) {
			s.inStr = false
			if s.depth == 0 {
				s.state = fsAfter
			}
		}
		return
	}
	if s.literal {
		if r == ',' || r == '}' || r == ']' || isSpace(r) {
			s.literal = false
			if s.depth == 0 {
				s.state = fsAfter
				s.step(r)
				return
			}
		} else {
			return
		}
	}
	switch {
	case isSpace(r):
	case r == '"':
		s.inStr = true
	case r == '{' || r == '[':
		s.depth++
	case r == '}' || r == ']':
		if s.depth == 0 {
			s.fail()
			return
		}
		s.depth--
		if s.depth == 0 {
			s.state = fsAfter
		}
	case r == ',' || r == ':':
		if s.depth == 0 {
			s.fail()
		}
	default:
		s.literal = true
	}
}

// readString consumes one rune of a JSON string into dst, decoding escapes;
// it returns true at the closing quote.
func (s *FieldStream) readString(r rune, dst *strings.Builder) bool {
	switch {
	case s.escape == 1:
		s.escape = 0
		var c rune
		switch r {
		case '"', '\\', '/':
			c = r
		case 'b':
			c = '\b'
		case 'f':
			c = '\f'
		case 'n':
			c = '\n'
		case 'r':
			c = '\r'
		case 't':
			c = '\t'
		case 'u':
			s.escape, s.code = 2, 0
			return false
		default:
			s.fail()
			return false
		}
		s.emit(c, dst)
		return false
	case s.escape >= 2:
		v, ok := hexValue(r)
		if !ok {
			s.fail()
			return false
		}
		s.code = s.code<<4 | v
		if s.escape < 5 {
			s.escape++
			return false
		}
		s.escape = 0
		s.unit(s.code, dst)
		return false
	case r == '\\':
		s.escape = 1
		return false
	case r == '"':
		s.dropHigh(dst)
		return true
	case r < 0x20:
		s.fail() // raw control characters are not valid JSON
		return false
	default:
		s.emit(r, dst)
		return false
	}
}

// unit takes one UTF-16 code unit from a \u escape; surrogates are paired
// across escapes, a lone one becomes U+FFFD as encoding/json does.
func (s *FieldStream) unit(u rune, dst *strings.Builder) {
	switch {
	case utf16.IsSurrogate(u) && u < 0xDC00: // high
		s.dropHigh(dst)
		s.high = u
	case utf16.IsSurrogate(u): // low
		if s.high != 0 {
			r := utf16.DecodeRune(s.high, u)
			s.high = 0
			dst.WriteRune(r)
			return
		}
		dst.WriteRune(utf8.RuneError)
	default:
		s.emit(u, dst)
	}
}

// emit writes a decoded rune, first settling a pending high surrogate.
func (s *FieldStream) emit(r rune, dst *strings.Builder) {
	s.dropHigh(dst)
	dst.WriteRune(r)
}

func (s *FieldStream) dropHigh(dst *strings.Builder) {
	if s.high != 0 {
		dst.WriteRune(utf8.RuneError)
		s.high = 0
	}
}

func hexValue(r rune) (rune, bool) {
	switch {
	case r >= '0' && r <= '9':
		return r - '0', true
	case r >= 'a' && r <= 'f':
		return r - 'a' + 10, true
	case r >= 'A' && r <= 'F':
		return r - 'A' + 10, true
	}
	return 0, false
}
