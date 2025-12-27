// Package syllable provides accurate syllable counting for English text.
// Ported from https://github.com/words/syllable (MIT License)
package readability

import (
	"bufio"
	"io"
	"strings"
	"unicode"
)

// problematic contains words that don't follow standard syllable rules.
// These are checked before applying heuristics.
var problematic = map[string]int{
	"abalone": 4, "abare": 3, "abbruzzese": 4, "abed": 2, "aborigine": 5,
	"abruzzese": 4, "acreage": 3, "adame": 3, "adieu": 2, "adobe": 3,
	"anemone": 4, "anyone": 3, "apache": 3, "aphrodite": 4, "apostrophe": 4,
	"ariadne": 4, "cafe": 2, "calliope": 4, "catastrophe": 4, "chile": 2,
	"chloe": 2, "circe": 2, "coyote": 3, "daphne": 2, "epitome": 4,
	"eurydice": 4, "euterpe": 3, "every": 2, "everywhere": 3, "forever": 3,
	"gethsemane": 4, "guacamole": 4, "hermione": 4, "hyperbole": 4, "jesse": 2,
	"jukebox": 2, "karate": 3, "machete": 3, "maybe": 2, "naive": 2,
	"newlywed": 3, "penelope": 4, "people": 2, "persephone": 4, "phoebe": 2,
	"pulse": 1, "queue": 1, "recipe": 3, "riverbed": 3, "sesame": 3,
	"shoreline": 2, "simile": 3, "snuffleupagus": 5, "sometimes": 2, "syncope": 3,
	"tamale": 3, "waterbed": 3, "wednesday": 2, "yosemite": 4, "zoe": 2,
	// Additional problematic words
	"synecdoche": 4, "psyche": 2, "andre": 2, "andres": 2,
	"beautiful": 3, "video": 3, "audio": 3, "studio": 3, "encyclopedia": 6,
	"aborigines": 5, "acmes": 2, "apostrophes": 4, "adobes": 3,
	"antitheses": 5, "axes": 2, "bases": 2, "caches": 2, "calliopes": 4,
	"catastrophes": 4, "coyotes": 3, "epitomes": 4, "ganaches": 3,
	"karates": 3, "machetes": 3, "mustaches": 3, "niches": 2, "penises": 3,
	"psyches": 2, "recaches": 3, "recipes": 3, "sesames": 3, "similes": 3,
	"syncopes": 3, "tamales": 3, "breathe": 1, "breathes": 1, "blithe": 1,
	"clothes": 1, "lathe": 1, "lathes": 1, "scythe": 1, "scythes": 1,
	"tithe": 1, "tithes": 1, "soothe": 1, "soothes": 1, "loathe": 1, "loathes": 1,
}

// Counter provides streaming syllable counting.
type Counter struct {
	total int
	word  strings.Builder
}

// NewCounter creates a new syllable counter.
func NewCounter() *Counter {
	return &Counter{}
}

// Count returns the number of syllables in a string.
func Count(text string) int {
	c := NewCounter()
	c.WriteString(text)
	return c.Total()
}

// CountReader counts syllables from an io.Reader.
func CountReader(r io.Reader) (int, error) {
	c := NewCounter()
	if _, err := c.ReadFrom(r); err != nil {
		return 0, err
	}
	return c.Total(), nil
}

// WriteString processes a string for syllable counting.
func (c *Counter) WriteString(s string) {
	for _, r := range s {
		c.writeRune(r)
	}
}

// Write implements io.Writer for streaming.
func (c *Counter) Write(p []byte) (n int, err error) {
	c.WriteString(string(p))
	return len(p), nil
}

// ReadFrom reads from an io.Reader and counts syllables.
// Implements io.ReaderFrom interface.
func (c *Counter) ReadFrom(r io.Reader) (n int64, err error) {
	br := bufio.NewReader(r)
	for {
		ru, size, err := br.ReadRune()
		if err == io.EOF {
			break
		}
		if err != nil {
			return n, err
		}
		n += int64(size)
		c.writeRune(ru)
	}
	c.flushWord()
	return n, nil
}

// Total returns the current syllable count, flushing any pending word.
func (c *Counter) Total() int {
	c.flushWord()
	return c.total
}

// Reset clears the counter state.
func (c *Counter) Reset() {
	c.total = 0
	c.word.Reset()
}

func (c *Counter) writeRune(r rune) {
	r = unicode.ToLower(r)

	// Skip apostrophes within words
	if r == '\'' || r == '\u2019' || r == '\u2018' {
		return
	}

	if isLetter(r) {
		if n := normalizeRune(r); n != 0 {
			c.word.WriteRune(n)
		} else {
			c.word.WriteRune(r)
		}
	} else {
		c.flushWord()
	}
}

func (c *Counter) flushWord() {
	if c.word.Len() > 0 {
		c.total += countWord(c.word.String())
		c.word.Reset()
	}
}

// countWord counts syllables in a single normalized lowercase word.
func countWord(word string) int {
	n := len(word)
	if n == 0 {
		return 0
	}
	if n < 3 {
		return 1
	}

	// Check problematic words first
	if count, ok := problematic[word]; ok {
		return count
	}

	// Check singular form
	if singular := singularize(word); singular != word {
		if count, ok := problematic[singular]; ok {
			return count
		}
	}

	count := 0

	// Count and strip affixes
	word, added := stripAffixes(word)
	count += added

	// Count vowel groups in remaining text
	count += countVowelGroups(word)

	// Apply pattern-based adjustments
	count += monosyllabicAdjustments(word)
	count += doubleSyllabicAdjustments(word)

	if count < 1 {
		return 1
	}
	return count
}

// stripAffixes removes known prefixes/suffixes and returns syllable count for them.
func stripAffixes(word string) (string, int) {
	count := 0
	n := len(word)

	// Triple syllable suffixes (check first, most specific)
	tripleSuffixes := []string{"ologies", "ologist", "onomist", "ography", "ologies", "ology", "onomy"}
	for _, suffix := range tripleSuffixes {
		if strings.HasSuffix(word, suffix) && n > len(suffix)+1 {
			count += 3
			word = word[:n-len(suffix)]
			n = len(word)
			break
		}
	}

	// Double syllable prefixes
	doublePrefixes := []string{
		"counter", "hyper", "afore", "infra", "intra", "inter",
		"ultra", "under", "extra", "above", "anti", "ante", "over",
		"semi", "agri", "micro", "mega", "kilo", "pico", "nano", "macro", "dia",
	}
	for _, prefix := range doublePrefixes {
		if strings.HasPrefix(word, prefix) && len(word) > len(prefix)+1 {
			count += 2
			word = word[len(prefix):]
			n = len(word)
			break
		}
	}

	// Double syllable suffixes
	doubleSuffixes := []string{
		"efully", "fully", "berry", "woman", "women", "ening", "ening",
	}
	for _, suffix := range doubleSuffixes {
		if strings.HasSuffix(word, suffix) && n > len(suffix)+1 {
			count += 2
			word = word[:n-len(suffix)]
			n = len(word)
			break
		}
	}

	// Check for -ing endings that add syllables
	if strings.HasSuffix(word, "ying") || strings.HasSuffix(word, "eeing") {
		count += 2
		word = word[:n-3]
		n = len(word)
	}

	// Single syllable prefixes
	singlePrefixes := []string{
		"fore", "ware", "none", "non", "out", "post", "sub", "pre", "pro", "dis", "mis", "un",
	}
	for _, prefix := range singlePrefixes {
		if strings.HasPrefix(word, prefix) && len(word) > len(prefix)+1 {
			count++
			word = word[len(prefix):]
			n = len(word)
			break
		}
	}

	// Single syllable suffixes
	singleSuffixes := []string{
		"ness", "ment", "ship", "ward", "wise", "like", "less", "ful",
	}
	for _, suffix := range singleSuffixes {
		if strings.HasSuffix(word, suffix) && n > len(suffix)+1 {
			count++
			word = word[:n-len(suffix)]
			break
		}
	}

	return word, count
}

// countVowelGroups counts groups of consecutive vowels.
func countVowelGroups(word string) int {
	count := 0
	inVowel := false

	for _, r := range word {
		if isVowel(r) {
			if !inVowel {
				count++
				inVowel = true
			}
		} else {
			inVowel = false
		}
	}
	return count
}

// monosyllabicAdjustments returns negative adjustments for patterns
// that look like two syllables but are actually one.
func monosyllabicAdjustments(word string) int {
	adj := 0
	n := len(word)

	// Silent 'e' at end: make, love, etc.
	// Pattern: consonant + vowel + consonant + e$
	if n >= 4 && word[n-1] == 'e' {
		prev := word[n-2]
		if !isVowelByte(prev) && prev != 'l' { // but not -le words
			if n >= 4 && isVowelByte(word[n-3]) {
				adj--
			}
		}
	}

	// -ed endings that don't add a syllable
	// jumped, walked, etc. (but not wanted, needed)
	if n >= 4 && strings.HasSuffix(word, "ed") {
		prev := word[n-3]
		if prev != 't' && prev != 'd' && !isVowelByte(prev) {
			adj--
		}
	}

	// -es endings that don't add a syllable
	// makes, loves, etc. (but not boxes, wishes)
	if n >= 4 && strings.HasSuffix(word, "es") {
		prev := word[n-3]
		if prev != 's' && prev != 'x' && prev != 'z' &&
			!strings.HasSuffix(word, "shes") &&
			!strings.HasSuffix(word, "ches") {
			adj--
		}
	}

	// -ely endings: lovely, purely
	if strings.HasSuffix(word, "ely") {
		adj--
	}

	// -cia, -tia: special, initial
	if strings.HasSuffix(word, "cia") || strings.HasSuffix(word, "tia") {
		adj--
	}

	// -cial, -tial: special, partial
	if strings.HasSuffix(word, "cial") || strings.HasSuffix(word, "tial") {
		adj--
	}

	// -eous, -ious: gorgeous, delicious
	if strings.HasSuffix(word, "eous") || strings.HasSuffix(word, "ious") {
		adj--
	}

	// -gue, -que endings: league, vogue, unique
	if strings.HasSuffix(word, "gue") || strings.HasSuffix(word, "que") {
		adj--
	}

	// Silent diphthongs: eau, iou
	if strings.Contains(word, "eau") {
		adj--
	}
	if strings.Contains(word, "iou") && !strings.HasSuffix(word, "ious") {
		adj--
	}

	// -tion, -sion as single syllable (the 'io' doesn't add)
	if strings.HasSuffix(word, "tion") || strings.HasSuffix(word, "sion") {
		adj--
	}

	// awe patterns: awe, awed, awesome
	if strings.HasPrefix(word, "awe") && n <= 7 {
		adj--
	}

	// -giu- pattern: anguish
	if strings.Contains(word, "giu") {
		idx := strings.Index(word, "giu")
		if idx > 0 && !isVowelByte(word[idx-1]) {
			adj--
		}
	}

	// uai pattern: quail
	if strings.Contains(word, "uai") {
		adj--
	}

	// sia$ pattern: amnesia, Asia
	if strings.HasSuffix(word, "sia") {
		adj--
	}

	return adj
}

// doubleSyllabicAdjustments returns positive adjustments for patterns
// that look like one syllable but are actually two.
func doubleSyllabicAdjustments(word string) int {
	adj := 0
	n := len(word)

	// -ism, -asm: organism, enthusiasm
	if strings.HasSuffix(word, "ism") || strings.HasSuffix(word, "asm") {
		adj++
	}

	// -thm: algorithm, rhythm (but rhythm is 2 anyway)
	if strings.HasSuffix(word, "thm") {
		adj++
	}

	// -ier, -iest: happier, happiest
	if strings.HasSuffix(word, "ier") || strings.HasSuffix(word, "iest") {
		adj++
	}

	// -eo-: video, stereo, neon
	if strings.Contains(word, "eo") {
		idx := strings.Index(word, "eo")
		// but not -eous (already handled as monosyllabic)
		if idx+2 < n && word[idx+2] != 'u' {
			adj++
		}
	}

	// -ia- in middle: piano, Diana, variable
	for i := 1; i < n-2; i++ {
		if word[i] == 'i' && word[i+1] == 'a' {
			prev := word[i-1]
			// but not -cia, -tia, -sia (handled as monosyllabic)
			if prev != 'c' && prev != 't' && prev != 's' {
				adj++
			}
			break
		}
	}

	// -io-: radio, ratio, but not -tion/-sion
	if strings.Contains(word, "io") &&
		!strings.Contains(word, "tion") &&
		!strings.Contains(word, "sion") {
		adj++
	}

	// -iu-: stadium, medium
	if strings.Contains(word, "iu") {
		adj++
	}

	// -ua-: actual, gradual
	if strings.Contains(word, "ua") && !strings.Contains(word, "qua") {
		adj++
	}

	// -uo-: duo, quota type
	if strings.Contains(word, "uo") {
		adj++
	}

	// -ii-: radii, alibi
	if strings.Contains(word, "ii") {
		adj++
	}

	// -uu-: vacuum, continuum
	if strings.Contains(word, "uu") {
		adj++
	}

	// react, create patterns
	if strings.Contains(word, "react") {
		adj++
	}
	if strings.Contains(word, "creat") && !strings.Contains(word, "creatu") {
		adj++
	}

	// -dea-: idea, ideal
	if strings.Contains(word, "dea") {
		adj++
	}

	// -real-: real, unreal, reality
	if strings.Contains(word, "real") {
		adj++
	}

	// -ience, -ient: science, patient
	if strings.Contains(word, "ien") {
		adj++
	}

	// -uity: continuity
	if strings.HasSuffix(word, "uity") {
		adj++
	}

	// -oing: doing, going (already two vowel groups, needs extra)
	// Actually this is handled by vowel groups correctly

	// -ying ending in context: studying, carrying
	if strings.HasSuffix(word, "ying") && n > 4 && !isVowelByte(word[n-5]) {
		adj++
	}

	// -uous: continuous, ambiguous
	if strings.HasSuffix(word, "uous") {
		adj++
	}

	// -eum, -eal: museum, cereal
	if strings.Contains(word, "eum") || strings.Contains(word, "eal") {
		adj++
	}

	// Three vowels in a row (excluding handled patterns)
	for i := 0; i < n-2; i++ {
		if isVowelByte(word[i]) && isVowelByte(word[i+1]) && isVowelByte(word[i+2]) {
			trio := word[i : i+3]
			// Skip known single-syllable trios
			if trio != "eau" && trio != "iou" && trio != "uai" {
				adj++
			}
			break
		}
	}

	// -ble endings after vowel: able,ible add syllable
	if n >= 4 && strings.HasSuffix(word, "ble") {
		prev := word[n-4]
		if isVowelByte(prev) || prev == 'm' || prev == 'r' {
			// humble, able, etc - the -le is already counted
		}
	}

	return adj
}

func isLetter(r rune) bool {
	return unicode.IsLetter(r)
}

func isVowel(r rune) bool {
	switch r {
	case 'a', 'e', 'i', 'o', 'u', 'y':
		return true
	}
	return false
}

func isVowelByte(b byte) bool {
	switch b {
	case 'a', 'e', 'i', 'o', 'u', 'y':
		return true
	}
	return false
}

// normalizeRune converts accented characters to their base ASCII form.
func normalizeRune(r rune) rune {
	switch {
	case r >= 'à' && r <= 'å':
		return 'a'
	case r == 'æ':
		return 'a'
	case r == 'ç':
		return 'c'
	case r >= 'è' && r <= 'ë':
		return 'e'
	case r >= 'ì' && r <= 'ï':
		return 'i'
	case r == 'ñ':
		return 'n'
	case r >= 'ò' && r <= 'ö':
		return 'o'
	case r >= 'ù' && r <= 'ü':
		return 'u'
	case r == 'ý' || r == 'ÿ':
		return 'y'
	}
	return 0
}

// singularize provides basic English singularization.
func singularize(word string) string {
	n := len(word)
	if n < 3 {
		return word
	}

	// -ies -> -y: babies -> baby
	if strings.HasSuffix(word, "ies") && n > 4 {
		return word[:n-3] + "y"
	}

	// -es -> base for sibilants: boxes -> box
	if strings.HasSuffix(word, "es") && n > 3 {
		base := word[:n-2]
		lastChar := base[len(base)-1]
		if lastChar == 's' || lastChar == 'x' || lastChar == 'z' ||
			strings.HasSuffix(base, "sh") || strings.HasSuffix(base, "ch") {
			return base
		}
		// Otherwise just remove 's': makes -> make
		return word[:n-1]
	}

	// -s -> base: cats -> cat (but not -ss: glass)
	if strings.HasSuffix(word, "s") && !strings.HasSuffix(word, "ss") {
		return word[:n-1]
	}

	return word
}
