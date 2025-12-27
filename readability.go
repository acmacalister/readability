// Package readability provides text readability metrics including
// Flesch-Kincaid Grade Level and Flesch Reading Ease scores.
package readability

import (
	"bufio"
	"io"
	"unicode"
)

// Stats holds the basic text statistics needed for readability calculations.
type Stats struct {
	Characters int // Letter/digit count (for ARI)
	Words      int
	Sentences  int
	Syllables  int
}

// Analyzer provides streaming text analysis for readability metrics.
type Analyzer struct {
	stats       Stats
	inWord      bool
	syllCounter *Counter
}

// NewAnalyzer creates a new text analyzer.
func NewAnalyzer() *Analyzer {
	return &Analyzer{
		syllCounter: NewCounter(),
	}
}

// Analyze extracts readability statistics from a string.
func Analyze(text string) Stats {
	a := NewAnalyzer()
	a.WriteString(text)
	return a.Stats()
}

// AnalyzeReader extracts readability statistics from an io.Reader.
func AnalyzeReader(r io.Reader) (Stats, error) {
	a := NewAnalyzer()
	if _, err := a.ReadFrom(r); err != nil {
		return Stats{}, err
	}
	return a.Stats(), nil
}

// WriteString processes a string for analysis.
func (a *Analyzer) WriteString(s string) {
	for _, r := range s {
		a.writeRune(r)
	}
}

// Write implements io.Writer for streaming analysis.
func (a *Analyzer) Write(p []byte) (n int, err error) {
	a.WriteString(string(p))
	return len(p), nil
}

// ReadFrom reads and analyzes text from an io.Reader.
// Implements io.ReaderFrom interface.
func (a *Analyzer) ReadFrom(r io.Reader) (n int64, err error) {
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
		a.writeRune(ru)
	}
	return n, nil
}

// Stats returns the computed statistics. Safe to call multiple times.
func (a *Analyzer) Stats() Stats {
	stats := a.stats
	stats.Syllables = a.syllCounter.Total()

	// Ensure at least 1 sentence if there's text
	if stats.Words > 0 && stats.Sentences == 0 {
		stats.Sentences = 1
	}

	return stats
}

// Reset clears all analyzer state.
func (a *Analyzer) Reset() {
	a.stats = Stats{}
	a.inWord = false
	a.syllCounter.Reset()
}

func (a *Analyzer) writeRune(r rune) {
	// Pass to syllable counter
	a.syllCounter.WriteString(string(r))

	// Character counting (letters and digits only, for ARI)
	if unicode.IsLetter(r) || unicode.IsDigit(r) {
		a.stats.Characters++
	}

	// Word counting
	if isWordChar(r) {
		if !a.inWord {
			a.stats.Words++
			a.inWord = true
		}
	} else {
		a.inWord = false
	}

	// Sentence counting (., !, ?)
	if isSentenceEnd(r) {
		a.stats.Sentences++
	}
}

func isWordChar(r rune) bool {
	return unicode.IsLetter(r) || unicode.IsDigit(r) || r == '\'' || r == '\u2019'
}

func isSentenceEnd(r rune) bool {
	return r == '.' || r == '!' || r == '?'
}

// FleschKincaidGrade returns the Flesch-Kincaid Grade Level for a string.
// The result maps directly to US grade levels:
//   - 1.0 = 1st grade
//   - 5.0 = 5th grade
//   - 12.0 = 12th grade (senior)
//   - 13+ = college level
func FleschKincaidGrade(text string) float64 {
	return FleschKincaidGradeFromStats(Analyze(text))
}

// FleschKincaidGradeReader calculates grade level from an io.Reader.
func FleschKincaidGradeReader(r io.Reader) (float64, error) {
	stats, err := AnalyzeReader(r)
	if err != nil {
		return 0, err
	}
	return FleschKincaidGradeFromStats(stats), nil
}

// FleschKincaidGradeFromStats calculates grade level from pre-computed stats.
// Formula: 0.39 × (words/sentences) + 11.8 × (syllables/words) − 15.59
func FleschKincaidGradeFromStats(stats Stats) float64 {
	if stats.Words == 0 || stats.Sentences == 0 {
		return 0
	}

	wordsPerSentence := float64(stats.Words) / float64(stats.Sentences)
	syllablesPerWord := float64(stats.Syllables) / float64(stats.Words)

	grade := 0.39*wordsPerSentence + 11.8*syllablesPerWord - 15.59

	// Clamp to reasonable range
	if grade < 0 {
		return 0
	}
	return grade
}

// FleschReadingEase returns the Flesch Reading Ease score for a string.
// Scores range from 0-100 (higher = easier to read):
//   - 90-100: Very easy (5th grade)
//   - 80-89: Easy (6th grade)
//   - 70-79: Fairly easy (7th grade)
//   - 60-69: Standard (8th-9th grade)
//   - 50-59: Fairly difficult (10th-12th grade)
//   - 30-49: Difficult (college)
//   - 0-29: Very difficult (college graduate)
func FleschReadingEase(text string) float64 {
	return FleschReadingEaseFromStats(Analyze(text))
}

// FleschReadingEaseReader calculates reading ease from an io.Reader.
func FleschReadingEaseReader(r io.Reader) (float64, error) {
	stats, err := AnalyzeReader(r)
	if err != nil {
		return 0, err
	}
	return FleschReadingEaseFromStats(stats), nil
}

// FleschReadingEaseFromStats calculates reading ease from pre-computed stats.
// Formula: 206.835 − 1.015 × (words/sentences) − 84.6 × (syllables/words)
func FleschReadingEaseFromStats(stats Stats) float64 {
	if stats.Words == 0 || stats.Sentences == 0 {
		return 0
	}

	wordsPerSentence := float64(stats.Words) / float64(stats.Sentences)
	syllablesPerWord := float64(stats.Syllables) / float64(stats.Words)

	return 206.835 - 1.015*wordsPerSentence - 84.6*syllablesPerWord
}

// AutomatedReadabilityIndex returns the ARI score for a string.
// Uses character count instead of syllables, making it faster to compute.
// Output is a US grade level approximation.
func AutomatedReadabilityIndex(text string) float64 {
	return AutomatedReadabilityIndexFromStats(Analyze(text))
}

// AutomatedReadabilityIndexReader calculates ARI from an io.Reader.
func AutomatedReadabilityIndexReader(r io.Reader) (float64, error) {
	stats, err := AnalyzeReader(r)
	if err != nil {
		return 0, err
	}
	return AutomatedReadabilityIndexFromStats(stats), nil
}

// AutomatedReadabilityIndexFromStats calculates ARI from pre-computed stats.
// Formula: 4.71 × (characters/words) + 0.5 × (words/sentences) − 21.43
func AutomatedReadabilityIndexFromStats(stats Stats) float64 {
	if stats.Words == 0 || stats.Sentences == 0 {
		return 0
	}

	charsPerWord := float64(stats.Characters) / float64(stats.Words)
	wordsPerSentence := float64(stats.Words) / float64(stats.Sentences)

	ari := 4.71*charsPerWord + 0.5*wordsPerSentence - 21.43

	if ari < 0 {
		return 0
	}
	return ari
}

// GunningFogIndex returns the Gunning Fog Index for a string.
// Output is a US grade level approximation.
// Note: This is an approximation as it estimates complex words from syllable count.
func GunningFogIndex(text string) float64 {
	return GunningFogIndexFromStats(Analyze(text))
}

// GunningFogIndexFromStats calculates Gunning Fog from pre-computed stats.
// Formula: 0.4 × [(words/sentences) + 100 × (complex words/words)]
// Complex words are estimated as words with 3+ syllables.
func GunningFogIndexFromStats(stats Stats) float64 {
	if stats.Words == 0 || stats.Sentences == 0 {
		return 0
	}

	wordsPerSentence := float64(stats.Words) / float64(stats.Sentences)

	// Estimate complex words: assume average syllables per word,
	// and estimate percentage of 3+ syllable words
	avgSyllables := float64(stats.Syllables) / float64(stats.Words)
	// Rough estimate: if average is 1.5, few complex words; if 2.5, many
	complexRatio := (avgSyllables - 1.0) / 2.0
	if complexRatio < 0 {
		complexRatio = 0
	}
	if complexRatio > 1 {
		complexRatio = 1
	}

	return 0.4 * (wordsPerSentence + 100*complexRatio)
}

// SMOGIndex returns the SMOG (Simple Measure of Gobbledygook) index.
// Most accurate for texts with 30+ sentences.
// Output is a US grade level approximation.
func SMOGIndex(text string) float64 {
	return SMOGIndexFromStats(Analyze(text))
}

// SMOGIndexFromStats calculates SMOG index from pre-computed stats.
func SMOGIndexFromStats(stats Stats) float64 {
	if stats.Words == 0 || stats.Sentences == 0 {
		return 0
	}

	// Estimate polysyllabic words (3+ syllables)
	avgSyllables := float64(stats.Syllables) / float64(stats.Words)
	polysyllableRatio := (avgSyllables - 1.3) / 1.5
	if polysyllableRatio < 0 {
		polysyllableRatio = 0
	}

	polysyllables := float64(stats.Words) * polysyllableRatio

	// SMOG formula: 1.0430 × √(polysyllables × 30/sentences) + 3.1291
	return 1.0430*sqrt(polysyllables*30/float64(stats.Sentences)) + 3.1291
}

// sqrt computes square root using Newton's method (avoids math import).
func sqrt(x float64) float64 {
	if x <= 0 {
		return 0
	}
	z := x / 2
	for i := 0; i < 10; i++ {
		z = (z + x/z) / 2
	}
	return z
}

// ColemanLiauIndex returns the Coleman-Liau Index.
// Uses character count instead of syllables.
// Output is a US grade level approximation.
func ColemanLiauIndex(text string) float64 {
	return ColemanLiauIndexFromStats(Analyze(text))
}

// ColemanLiauIndexFromStats calculates Coleman-Liau from pre-computed stats.
// Formula: 0.0588 × L − 0.296 × S − 15.8
// where L = average letters per 100 words, S = average sentences per 100 words
func ColemanLiauIndexFromStats(stats Stats) float64 {
	if stats.Words == 0 {
		return 0
	}

	L := float64(stats.Characters) / float64(stats.Words) * 100
	S := float64(stats.Sentences) / float64(stats.Words) * 100

	cli := 0.0588*L - 0.296*S - 15.8

	if cli < 0 {
		return 0
	}
	return cli
}
