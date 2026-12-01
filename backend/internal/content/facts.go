package content

import (
	"regexp"
	"strconv"
	"strings"
	"unicode"

	"golang.org/x/text/unicode/norm"
)

// A fact is something a text states that the brief has to back (R12):
// a percentage, an amount, a link, a coupon, a date, a deadline, or an
// unsubscribe phrase. key compares; value is shown to the marketer.
type fact struct {
	kind  string
	key   string
	value string
}

const (
	kindPercent     = "percent"
	kindAmount      = "amount"
	kindURL         = "url"
	kindCoupon      = "coupon"
	kindDate        = "date"
	kindDeadline    = "deadline"
	kindUnsubscribe = "unsubscribe"
)

// scan holds a text twice, rune by rune aligned: the original (NFKC, so
// "％30" is "%30"; variables masked) and a folded copy for matching (Turkish
// lower case, ş→s and the like, apostrophes and dashes unified, white space
// as plain spaces). Extractors mask what they take, so a later extractor
// cannot read "%12.5" as a date or "99.90 TL" as a percentage.
type scan struct {
	orig []rune
	low  []rune
}

func prepare(text string) *scan {
	text = norm.NFKC.String(text)
	orig := []rune(text)
	idx := runeIndex(text)
	for _, m := range placeholder.FindAllStringIndex(text, -1) {
		for i := idx[m[0]]; i < idx[m[1]]; i++ {
			orig[i] = ' '
		}
	}
	low := make([]rune, len(orig))
	for i, r := range orig {
		low[i] = fold(r)
	}
	return &scan{orig: orig, low: low}
}

// runeIndex maps every byte offset of s (and len(s)) to a rune offset;
// regexp reports byte offsets, the scan works in runes.
func runeIndex(s string) []int {
	idx := make([]int, len(s)+1)
	n := 0
	for i := range s { // i is the byte offset of each rune start
		idx[i] = n
		n++
	}
	idx[len(s)] = n
	cur := 0
	for i := 0; i < len(s); i++ {
		if isRuneStart(s[i]) {
			cur = idx[i]
		} else {
			idx[i] = cur
		}
	}
	return idx
}

func isRuneStart(b byte) bool { return b&0xC0 != 0x80 }

func fold(r rune) rune {
	switch r {
	case '’', '‘', '`', '´', 'ʼ':
		return '\''
	case '–', '—':
		return '-'
	}
	if unicode.IsSpace(r) {
		return ' '
	}
	r = unicode.TurkishCase.ToLower(r)
	switch r {
	case 'ç':
		return 'c'
	case 'ğ':
		return 'g'
	case 'ı', 'î':
		return 'i'
	case 'ö':
		return 'o'
	case 'ş':
		return 's'
	case 'ü', 'û':
		return 'u'
	case 'â':
		return 'a'
	}
	return r
}

// each runs re over the folded text and calls fn with the rune offsets of
// the match and its groups (-1 when a group did not take part); the matched
// runes are masked afterwards when fn reports it used them.
func (s *scan) each(re *regexp.Regexp, fn func(g []int) bool) {
	text := string(s.low)
	idx := runeIndex(text)
	var used [][2]int
	for _, m := range re.FindAllStringSubmatchIndex(text, -1) {
		g := make([]int, len(m))
		for i, b := range m {
			g[i] = -1
			if b >= 0 {
				g[i] = idx[b]
			}
		}
		if fn(g) {
			used = append(used, [2]int{g[0], g[1]})
		}
	}
	for _, u := range used {
		for i := u[0]; i < u[1]; i++ {
			s.low[i], s.orig[i] = ' ', ' '
		}
	}
}

func (s *scan) lowText(a, b int) string  { return string(s.low[a:b]) }
func (s *scan) origText(a, b int) string { return string(s.orig[a:b]) }

var (
	urlRe = regexp.MustCompile(`(?:https?://|www\.)[^\s<>"'(){}\[\]]+|` +
		`\b[a-z0-9](?:[a-z0-9-]*[a-z0-9])?(?:\.[a-z0-9](?:[a-z0-9-]*[a-z0-9])?)*\.(?:com|net|org|info|biz|io|co|app|shop|store|online|site|tr)\b(?:/[^\s<>"'(){}\[\]]*)?`)

	number     = `(\d{1,3}(?:[. ]\d{3})+(?:,\d{1,2})?|\d+(?:[.,]\d{1,2})?)`
	amountRe   = regexp.MustCompile(number + ` ?(?:(tl|try|lira|usd|dolar|eur|euro)\b|(₺|\$|€))`)
	amountPre  = regexp.MustCompile(`(₺|\$|€) ?` + number)
	thousands  = regexp.MustCompile(`^\d{1,3}(?:[. ]\d{3})+(?:,\d+)?$`)
	percentPre = regexp.MustCompile(`% ?(\d+(?:[.,]\d+)?)(?: ?- ?%? ?(\d+(?:[.,]\d+)?))?`)
	percentSuf = regexp.MustCompile(`(\d+(?:[.,]\d+)?) ?%`)
	percentTR  = regexp.MustCompile(`\byuzde ?(\d+(?:[.,]\d+)?)`)

	couponAfter = regexp.MustCompile(`\b(?:kupon(?: kodu)?|promosyon kodu|indirim kodu|kod(?:u|unu|uyla|la)?) *[:=]? *([a-z0-9][a-z0-9-]{2,19})\b`)
	couponAlone = regexp.MustCompile(`\b[a-z0-9]{5,20}\b`)

	months     = []string{"ocak", "subat", "mart", "nisan", "mayis", "haziran", "temmuz", "agustos", "eylul", "ekim", "kasim", "aralik"}
	monthNames = []string{"Ocak", "Şubat", "Mart", "Nisan", "Mayıs", "Haziran", "Temmuz", "Ağustos", "Eylül", "Ekim", "Kasım", "Aralık"}
	monthAlt   = strings.Join(months, "|")
	dateMonth  = regexp.MustCompile(`\b(\d{1,2}) (` + monthAlt + `)`)
	dateDot    = regexp.MustCompile(`\b(\d{1,2})\.(\d{1,2})(?:\.(\d{2,4}))?\b`)
	dateSlash  = regexp.MustCompile(`\b(\d{1,2})/(\d{1,2})/(\d{2,4})\b`)

	numberWords = map[string]string{"bir": "1", "iki": "2", "uc": "3", "dort": "4", "bes": "5", "alti": "6", "yedi": "7", "sekiz": "8", "dokuz": "9", "on": "10"}
	units       = map[string]string{"gun": "gün", "saat": "saat", "hafta": "hafta", "ay": "ay"}
	deadlines   = []struct {
		re      *regexp.Regexp
		display func(g []string) string
	}{
		{regexp.MustCompile(`\bson (\d+|bir|iki|uc|dort|bes|alti|yedi|sekiz|dokuz|on) (gun|saat|hafta|ay)`), func(g []string) string {
			n := g[1]
			if w, ok := numberWords[n]; ok {
				n = w
			}
			return "son " + n + " " + units[g[2]]
		}},
		{regexp.MustCompile(`\bson gun\b`), fixed("son gün")},
		{regexp.MustCompile(`\bson firsat`), fixed("son fırsat")},
		{regexp.MustCompile(`\bsinirli sure`), fixed("sınırlı süre")},
		{regexp.MustCompile(`\b(?:sadece|yalnizca) bugun`), fixed("sadece bugün")},
		{regexp.MustCompile(`\bbugune ozel`), fixed("bugüne özel")},
		{regexp.MustCompile(`\b(?:bu )?hafta ?sonuna kadar`), fixed("hafta sonuna kadar")},
		{regexp.MustCompile(`\b(?:bu )?ay sonuna kadar`), fixed("ay sonuna kadar")},
		{regexp.MustCompile(`\byil sonuna kadar`), fixed("yıl sonuna kadar")},
		{regexp.MustCompile(`\b(` + monthAlt + `) sonuna kadar`), func(g []string) string { return monthName(g[1]) + " sonuna kadar" }},
		{regexp.MustCompile(`\byarin(?:a)? kadar`), fixed("yarına kadar")},
		{regexp.MustCompile(`\bstoklarla sinirli`), fixed("stoklarla sınırlı")},
		{regexp.MustCompile(`\b(\d+) saat (?:icinde|boyunca)`), func(g []string) string { return g[1] + " saat içinde" }},
	}

	// The English forms (D30): the English set's body ends with the
	// system's own English line too.
	unsubscribeRe = regexp.MustCompile(`\babonel\w* (?:iptal|sonlandir\w*|cik\w*)|\bliste(?:den|mizden) cik\w*|\b(?:e-?posta|mail|ileti)\w* almak istemiyor\w*` +
		`|\bunsubscrib\w*|\bopt(?:-| )?out\b|\bno longer (?:want|wish) to receive`)
)

func fixed(s string) func([]string) string { return func([]string) string { return s } }

func monthName(folded string) string {
	for i, m := range months {
		if m == folded {
			return monthNames[i]
		}
	}
	return folded
}

// normNumber writes a number one way: thousands separators dropped, the
// decimal comma as a dot, trailing zeros removed ("1.000" → "1000",
// "7,50" → "7.5").
func normNumber(s string) string {
	s = strings.TrimSpace(s)
	if thousands.MatchString(s) {
		s = strings.NewReplacer(".", "", " ", "").Replace(s)
	}
	s = strings.ReplaceAll(s, ",", ".")
	if strings.Contains(s, ".") {
		s = strings.TrimRight(strings.TrimRight(s, "0"), ".")
	}
	s = strings.TrimLeft(s, "0")
	if s == "" || s[0] == '.' {
		s = "0" + s
	}
	return s
}

func currency(word, symbol string) string {
	switch word + symbol {
	case "usd", "dolar", "$":
		return "USD"
	case "eur", "euro", "€":
		return "EUR"
	}
	return "TL"
}

// extract returns the facts of a text, in this order: links, amounts,
// percentages, coupons, dates, deadlines, unsubscribe phrases.
func extract(text string) []fact {
	s := prepare(text)
	var out []fact
	add := func(kind, key, value string) { out = append(out, fact{kind: kind, key: key, value: value}) }

	s.each(urlRe, func(g []int) bool {
		key := s.lowText(g[0], g[1])
		key = strings.TrimPrefix(strings.TrimPrefix(key, "https://"), "http://")
		key = strings.TrimPrefix(key, "www.")
		key = strings.TrimRight(key, ".,;:!?/")
		add(kindURL, key, key)
		return true
	})
	s.each(amountRe, func(g []int) bool {
		n := normNumber(s.lowText(g[2], g[3]))
		cur := currency(group(s, g, 4), group(s, g, 6))
		add(kindAmount, cur+":"+n, n+" "+cur)
		return true
	})
	s.each(amountPre, func(g []int) bool {
		n := normNumber(s.lowText(g[4], g[5]))
		cur := currency("", s.lowText(g[2], g[3]))
		add(kindAmount, cur+":"+n, n+" "+cur)
		return true
	})
	for _, re := range []*regexp.Regexp{percentPre, percentSuf, percentTR} {
		s.each(re, func(g []int) bool {
			for i := 2; i+1 < len(g); i += 2 {
				if g[i] >= 0 {
					n := normNumber(s.lowText(g[i], g[i+1]))
					add(kindPercent, n, "%"+n)
				}
			}
			return true
		})
	}
	s.each(couponAfter, func(g []int) bool {
		code := s.origText(g[2], g[3])
		if !couponLike(code, false) {
			return false
		}
		add(kindCoupon, s.lowText(g[2], g[3]), code)
		return true
	})
	s.each(couponAlone, func(g []int) bool {
		code := s.origText(g[0], g[1])
		if !couponLike(code, true) {
			return false
		}
		add(kindCoupon, s.lowText(g[0], g[1]), code)
		return true
	})
	s.each(dateMonth, func(g []int) bool {
		day, _ := strconv.Atoi(s.lowText(g[2], g[3]))
		month := monthIndex(s.lowText(g[4], g[5]))
		if day < 1 || day > 31 || month == 0 {
			return false
		}
		d := strconv.Itoa(day) + "." + strconv.Itoa(month)
		add(kindDate, d, d)
		return true
	})
	for _, re := range []*regexp.Regexp{dateDot, dateSlash} {
		s.each(re, func(g []int) bool {
			day, _ := strconv.Atoi(s.lowText(g[2], g[3]))
			month, _ := strconv.Atoi(s.lowText(g[4], g[5]))
			if day < 1 || day > 31 || month < 1 || month > 12 || afterWord(s, g[0], "saat") {
				return false
			}
			d := strconv.Itoa(day) + "." + strconv.Itoa(month)
			add(kindDate, d, d)
			return true
		})
	}
	for _, dl := range deadlines {
		s.each(dl.re, func(g []int) bool {
			groups := make([]string, len(g)/2)
			for i := range groups {
				if g[2*i] >= 0 {
					groups[i] = s.lowText(g[2*i], g[2*i+1])
				}
			}
			v := dl.display(groups)
			add(kindDeadline, v, v)
			return true
		})
	}
	s.each(unsubscribeRe, func(g []int) bool {
		v := strings.TrimSpace(s.origText(g[0], g[1]))
		add(kindUnsubscribe, v, v)
		return true
	})
	return out
}

func group(s *scan, g []int, i int) string {
	if g[i] < 0 {
		return ""
	}
	return s.lowText(g[i], g[i+1])
}

func monthIndex(folded string) int {
	for i, m := range months {
		if m == folded {
			return i + 1
		}
	}
	return 0
}

// afterWord reports whether the word just before rune offset at is w
// ("saat 10.30" is a time, not a date).
func afterWord(s *scan, at int, w string) bool {
	before := strings.TrimRight(string(s.low[:at]), " ")
	return strings.HasSuffix(before, " "+w) || before == w
}

// couponLike: letters and digits only, no lower-case letter in the original
// ("iPhone15" is a model name); a code standing alone must also mix letters
// and digits ("SMS" is not a code).
func couponLike(code string, alone bool) bool {
	letters, digits := 0, 0
	for _, r := range code {
		switch {
		case unicode.IsLower(r):
			return false
		case unicode.IsLetter(r):
			letters++
		case unicode.IsDigit(r):
			digits++
		case r == '-':
		default:
			return false
		}
	}
	if alone {
		return letters > 0 && digits > 0
	}
	return letters > 0
}
