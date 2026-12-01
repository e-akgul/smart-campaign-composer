// Package scrub finds secrets and personal data in text files (R50d): API
// keys, private keys, bearer tokens, literal passwords (quoted, unquoted, in
// environment variables and in connection URLs), e-mail addresses, Turkish
// mobile numbers and local user paths, including the project folder names
// Claude Code derives from them. Findings are masked, so running the check
// never copies a secret into a log or a transcript.
package scrub

import (
	"bufio"
	"bytes"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"scc/internal/textx"
)

// Finding is one match.
type Finding struct {
	Path   string
	Line   int
	Rule   string
	Masked string
}

func (f Finding) String() string {
	return fmt.Sprintf("%s:%d: %s: %s", f.Path, f.Line, f.Rule, f.Masked)
}

type rule struct {
	name  string
	re    *regexp.Regexp
	group int // submatch holding the sensitive value (0 = whole match)
	allow func(value string) bool
}

var rules = []rule{
	{name: "anthropic-api-key", re: regexp.MustCompile(`sk-ant-[A-Za-z0-9_\-]{8,}`)},
	{name: "aws-access-key", re: regexp.MustCompile(`\bAKIA[0-9A-Z]{16}\b`)},
	{name: "private-key", re: regexp.MustCompile(`-----BEGIN [A-Z ]*PRIVATE KEY-----`)},
	{name: "bearer-token", re: regexp.MustCompile(`(?i)\bbearer\s+([A-Za-z0-9\-._~+/]{20,}=*)`), group: 1},
	// Keywords include the Turkish şifre and parola (with the possessive forms),
	// because the session exports are in Turkish. Go's \b only knows ASCII
	// letters, so the boundary before the keyword is written out.
	{name: "password-literal", re: regexp.MustCompile(`(?i)(?:^|[^\p{L}\p{N}_])(?:password|passwd|pwd|şifre(?:m|si)?|parola(?:m|sı)?)["']?\s*[:=]\s*["']([^"'\s]{4,})["']`), group: 1, allow: placeholder},
	// "password: <value>" ending a line (YAML, config files, transcripts). Code
	// such as "Password: cfg.AppPassword," ends with a comma and is not matched.
	{name: "password-unquoted", re: regexp.MustCompile(`(?i)(?:^|[\s{,])(?:password|passwd|şifre(?:m|si)?|parola(?:m|sı)?)\s*:\s*([^\s"'#,;(){}\[\]]{4,})\s*$`), group: 1, allow: placeholder},
	// APP_DB_PASSWORD=<value> and, in compose files, POSTGRES_PASSWORD: <value>.
	{name: "password-env", re: regexp.MustCompile(`\b[A-Z0-9_]*PASSWORD\s*[=:]\s*([^\s#"'` + "`" + `]+)`), group: 1, allow: placeholder},
	{name: "url-password", re: regexp.MustCompile(`\b[a-z][a-z0-9+.\-]*://[^/\s:@]+:([^@\s/]+)@`), group: 1, allow: placeholder},
	{name: "email", re: regexp.MustCompile(`[A-Za-z0-9._%+\-]+@[A-Za-z0-9.\-]+\.[A-Za-z]{2,}`), allow: reservedEmail},
	{name: "phone-tr", re: regexp.MustCompile(`(?:^|[^0-9A-Za-z_+])((?:\+90|0)?[ ]?\(?5\d{2}\)?[ .\-]?\d{3}[ .\-]?\d{2}[ .\-]?\d{2})(?:$|[^0-9A-Za-z_])`), group: 1, allow: fictionalPhone},
	{name: "local-path", re: localPath, allow: genericUserPath},
	// Claude Code names project folders after the path: /Users/<name>/x becomes
	// -Users-<name>-x (scratchpad, memory and session directories).
	{name: "local-path-slug", re: regexp.MustCompile(`(?:^|[/\s"'])-(?:Users|home)-([A-Za-z0-9_]+)-`), group: 1, allow: genericUser},
}

// hints holds a cheap test per rule that every match of the rule passes (a
// substring its pattern always contains); the pattern runs only on lines that
// pass it, so the findings are the same. Without them the 34 MB session
// export took minutes under -race (Faz 6 close).
var hints = map[string]func(line string) bool{
	"anthropic-api-key": has("sk-ant-"),
	"aws-access-key":    has("AKIA"),
	"private-key":       has("PRIVATE KEY"),
	"bearer-token":      func(l string) bool { return strings.Contains(textx.LowerASCII(l), "bearer") },
	"password-literal":  passwordWord,
	"password-unquoted": passwordWord,
	"password-env":      has("PASSWORD"),
	"url-password":      func(l string) bool { return strings.Contains(l, "://") && strings.Contains(l, "@") },
	"email":             has("@"),
	"phone-tr":          manyDigits,
	"local-path":        has("/Users/", "/home/", `\Users\`),
	"local-path-slug":   has("-Users-", "-home-"),
}

func has(subs ...string) func(string) bool {
	return func(line string) bool {
		for _, s := range subs {
			if strings.Contains(line, s) {
				return true
			}
		}
		return false
	}
}

// passwordWord: the password rules' keywords in any case; the Turkish ones
// by an ASCII part that no case change touches.
func passwordWord(line string) bool {
	l := textx.LowerASCII(line)
	return strings.Contains(l, "pass") || strings.Contains(l, "pwd") || strings.Contains(l, "ifre") || strings.Contains(l, "arola")
}

// manyDigits: a Turkish mobile number has at least ten digits.
func manyDigits(line string) bool {
	n := 0
	for i := 0; i < len(line); i++ {
		if line[i] >= '0' && line[i] <= '9' {
			if n++; n >= 10 {
				return true
			}
		}
	}
	return false
}

var localPath = regexp.MustCompile(`(?:/Users/|/home/)([A-Za-z0-9._-]+)|[A-Za-z]:\\Users\\([^\\\s]+)`)

// placeholder accepts values that are clearly not real secrets: project
// placeholders, variable references and code or regex fragments.
func placeholder(v string) bool {
	for _, p := range []string{"demo-only-", "test-only-", "${", "$", "<", "***", "xxx", "(", "["} {
		if strings.HasPrefix(v, p) {
			return true
		}
	}
	return false
}

var reservedDomains = []string{"example.com", "example.org", "example.net", "anthropic.com"}

func reservedEmail(v string) bool {
	at := strings.LastIndexByte(v, '@')
	domain := textx.LowerASCII(v[at+1:])
	for _, d := range reservedDomains {
		if domain == d || strings.HasSuffix(domain, "."+d) {
			return true
		}
	}
	for _, tld := range []string{".example", ".test", ".invalid", ".localhost"} {
		if strings.HasSuffix(domain, tld) {
			return true
		}
	}
	return false
}

// fictionalPhone accepts the seed's fictional block +90 500 0xx xx xx.
func fictionalPhone(v string) bool {
	digits := strings.Map(func(r rune) rune {
		if r >= '0' && r <= '9' {
			return r
		}
		return -1
	}, v)
	digits = strings.TrimPrefix(digits, "90")
	digits = strings.TrimPrefix(digits, "0")
	return strings.HasPrefix(digits, "5000")
}

var genericUsers = map[string]bool{"Shared": true, "node": true, "nonroot": true, "runner": true, "user": true}

func genericUser(name string) bool { return genericUsers[name] }

func genericUserPath(v string) bool {
	m := localPath.FindStringSubmatch(v)
	if m == nil {
		return false
	}
	for _, name := range m[1:] {
		if name != "" {
			return genericUsers[name]
		}
	}
	return false
}

// Mask shows only a short prefix of a value.
func Mask(v string) string {
	r := []rune(v)
	if len(r) <= 6 {
		return strings.Repeat("*", len(r))
	}
	return string(r[:4]) + "…(" + fmt.Sprint(len(r)) + " chars)"
}

// ScanReader scans one text stream.
func ScanReader(path string, r io.Reader) ([]Finding, error) {
	var out []Finding
	sc := bufio.NewScanner(r)
	sc.Buffer(make([]byte, 64*1024), 8*1024*1024)
	line := 0
	for sc.Scan() {
		line++
		text := sc.Text()
		for _, ru := range rules {
			if h := hints[ru.name]; h != nil && !h(text) {
				continue
			}
			for _, m := range ru.re.FindAllStringSubmatch(text, -1) {
				value := m[ru.group]
				if value == "" {
					continue
				}
				check := value
				if ru.group == 0 {
					check = m[0]
				}
				if ru.allow != nil && ru.allow(check) {
					continue
				}
				out = append(out, Finding{Path: path, Line: line, Rule: ru.name, Masked: Mask(value)})
			}
		}
	}
	return out, sc.Err()
}

// ScanPaths scans files and directories (recursively). Hidden directories
// such as ai-sessions/.raw (unscrubbed staging) and binary files are skipped.
func ScanPaths(paths []string) ([]Finding, error) {
	var out []Finding
	for _, root := range paths {
		err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
			if err != nil {
				return err
			}
			if d.IsDir() {
				if path != root && strings.HasPrefix(d.Name(), ".") {
					return filepath.SkipDir
				}
				return nil
			}
			found, err := scanFile(path)
			if err != nil {
				return err
			}
			out = append(out, found...)
			return nil
		})
		if err != nil {
			return out, err
		}
	}
	return out, nil
}

func scanFile(path string) ([]Finding, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	head := b
	if len(head) > 8192 {
		head = head[:8192]
	}
	if bytes.IndexByte(head, 0) >= 0 {
		return nil, nil // binary
	}
	return ScanReader(path, bytes.NewReader(b))
}
