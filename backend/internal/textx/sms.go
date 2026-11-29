package textx

import "unicode/utf16"

// SMS encodings (R8e). They are information only: the limit is always 160
// code points (Y4); a Turkish SMS with ş, ğ or ı falls back to UCS-2 on a real
// operator and is billed as more parts.
const (
	EncodingGSM7 = "gsm7"
	EncodingUCS2 = "ucs2"
)

// SMSInfo describes how an SMS text would be encoded and split.
type SMSInfo struct {
	Encoding string `json:"encoding"`
	// Units are GSM-7 septets (extension characters count twice) or UTF-16
	// code units for UCS-2 (an emoji counts twice).
	Units int `json:"units"`
	Parts int `json:"parts"`
}

// gsm7Basic is the GSM 03.38 default alphabet; gsm7Extension needs an escape
// and therefore two septets.
var (
	gsm7Basic = makeSet("@£$¥èéùìòÇ\nØø\rÅåΔ_ΦΓΛΩΠΨΣΘΞÆæßÉ !\"#¤%&'()*+,-./0123456789:;<=>?" +
		"¡ABCDEFGHIJKLMNOPQRSTUVWXYZÄÖÑÜ§¿abcdefghijklmnopqrstuvwxyzäöñüà")
	gsm7Extension = makeSet("\f^{}\\[~]|€")
)

func makeSet(chars string) map[rune]bool {
	m := make(map[rune]bool, len(chars))
	for _, r := range chars {
		m[r] = true
	}
	return m
}

// SMS returns the encoding, the unit count and the number of parts of the NFC
// form of s.
func SMS(s string) SMSInfo {
	s = NFC(s)
	septets, gsm := 0, true
	for _, r := range s {
		switch {
		case gsm7Basic[r]:
			septets++
		case gsm7Extension[r]:
			septets += 2
		default:
			gsm = false
		}
	}
	if gsm {
		return SMSInfo{Encoding: EncodingGSM7, Units: septets, Parts: parts(septets, 160, 153)}
	}
	units := len(utf16.Encode([]rune(s)))
	return SMSInfo{Encoding: EncodingUCS2, Units: units, Parts: parts(units, 70, 67)}
}

func parts(units, single, multi int) int {
	switch {
	case units == 0:
		return 0
	case units <= single:
		return 1
	default:
		return (units + multi - 1) / multi
	}
}
