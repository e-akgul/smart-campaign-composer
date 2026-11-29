// Package ids generates the random identifiers of campaigns, versions and LLM
// call records (UUID version 4). Message ids are not random: the database
// derives them from campaign, channel and recipient (message_id(), D3).
package ids

import (
	"crypto/rand"
	"encoding/hex"
	"regexp"
)

// New returns a random UUIDv4 in canonical text form.
func New() string {
	var b [16]byte
	_, _ = rand.Read(b[:])
	b[6] = b[6]&0x0f | 0x40 // version 4
	b[8] = b[8]&0x3f | 0x80 // RFC 4122 variant
	h := hex.EncodeToString(b[:])
	return h[0:8] + "-" + h[8:12] + "-" + h[12:16] + "-" + h[16:20] + "-" + h[20:32]
}

var uuidText = regexp.MustCompile(`^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$`)

// Valid reports whether s is a canonical lowercase UUID.
func Valid(s string) bool { return uuidText.MatchString(s) }
