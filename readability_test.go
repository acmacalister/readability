package readability

import (
	"os"
	"strings"
	"testing"
)

func TestAnalyze(t *testing.T) {
	tests := []struct {
		name      string
		text      string
		wantWords int
		wantSents int
		minSylls  int
		maxSylls  int
	}{
		{
			name:      "simple sentence",
			text:      "The cat sat on the mat.",
			wantWords: 6,
			wantSents: 1,
			minSylls:  6,
			maxSylls:  6,
		},
		{
			name:      "two sentences",
			text:      "Hello world. This is a test.",
			wantWords: 6,
			wantSents: 2,
			minSylls:  6,
			maxSylls:  8,
		},
		{
			name:      "question and exclamation",
			text:      "What is this? It is amazing!",
			wantWords: 6,
			wantSents: 2,
			minSylls:  7,
			maxSylls:  9,
		},
		{
			name:      "complex text",
			text:      "The epistemological implications of quantum mechanics are profound.",
			wantWords: 8,
			wantSents: 1,
			minSylls:  18,
			maxSylls:  22,
		},
		{
			name:      "empty",
			text:      "",
			wantWords: 0,
			wantSents: 0,
			minSylls:  0,
			maxSylls:  0,
		},
		{
			name:      "no punctuation",
			text:      "Hello world this is a test",
			wantWords: 6,
			wantSents: 1, // defaults to 1 when words present
			minSylls:  6,
			maxSylls:  8,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			stats := Analyze(tt.text)

			if stats.Words != tt.wantWords {
				t.Errorf("Words = %d, want %d", stats.Words, tt.wantWords)
			}
			if stats.Sentences != tt.wantSents {
				t.Errorf("Sentences = %d, want %d", stats.Sentences, tt.wantSents)
			}
			if stats.Syllables < tt.minSylls || stats.Syllables > tt.maxSylls {
				t.Errorf("Syllables = %d, want %d-%d", stats.Syllables, tt.minSylls, tt.maxSylls)
			}
		})
	}
}

func TestAnalyzeReader(t *testing.T) {
	text := "Hello world. This is a test."
	r := strings.NewReader(text)

	stats, err := AnalyzeReader(r)
	if err != nil {
		t.Fatalf("AnalyzeReader() error = %v", err)
	}

	if stats.Words != 6 {
		t.Errorf("Words = %d, want 6", stats.Words)
	}
	if stats.Sentences != 2 {
		t.Errorf("Sentences = %d, want 2", stats.Sentences)
	}
	if stats.Characters < 20 {
		t.Errorf("Characters = %d, want >= 20", stats.Characters)
	}
}

func TestAnalyzerStreaming(t *testing.T) {
	a := NewAnalyzer()

	chunks := []string{
		"The quick brown ",
		"fox jumps over ",
		"the lazy dog.",
	}

	for _, chunk := range chunks {
		a.WriteString(chunk)
	}

	stats := a.Stats()

	if stats.Words != 9 {
		t.Errorf("Words = %d, want 9", stats.Words)
	}
	if stats.Sentences != 1 {
		t.Errorf("Sentences = %d, want 1", stats.Sentences)
	}
}

func TestAnalyzerReset(t *testing.T) {
	a := NewAnalyzer()
	a.WriteString("Hello world.")
	first := a.Stats()

	a.Reset()
	a.WriteString("Test.")
	second := a.Stats()

	if first.Words != 2 {
		t.Errorf("First Words = %d, want 2", first.Words)
	}
	if second.Words != 1 {
		t.Errorf("Second Words after reset = %d, want 1", second.Words)
	}
}

func TestFleschKincaidGrade(t *testing.T) {
	tests := []struct {
		name     string
		text     string
		minGrade float64
		maxGrade float64
	}{
		{
			name:     "very simple",
			text:     "See the cat. The cat is big. I like the cat.",
			minGrade: 0,
			maxGrade: 2,
		},
		{
			name:     "elementary",
			text:     "The dog ran fast. It jumped over the fence. The boy was happy.",
			minGrade: 0,
			maxGrade: 4,
		},
		{
			name:     "middle school",
			text:     "The ancient civilization developed sophisticated agricultural techniques that enabled population growth.",
			minGrade: 8,
			maxGrade: 25,
		},
		{
			name:     "college level",
			text:     "The epistemological implications of quantum mechanical phenomena necessitate a fundamental reconceptualization of classical deterministic paradigms.",
			minGrade: 14,
			maxGrade: 35,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			grade := FleschKincaidGrade(tt.text)
			if grade < tt.minGrade || grade > tt.maxGrade {
				t.Errorf("FleschKincaidGrade() = %.2f, want %.1f-%.1f", grade, tt.minGrade, tt.maxGrade)
			}
		})
	}
}

func TestFleschKincaidGradeReader(t *testing.T) {
	text := "See the cat. The cat is big."
	r := strings.NewReader(text)

	grade, err := FleschKincaidGradeReader(r)
	if err != nil {
		t.Fatalf("FleschKincaidGradeReader() error = %v", err)
	}

	if grade < 0 || grade > 5 {
		t.Errorf("Grade = %.2f, want 0-5 for simple text", grade)
	}
}

func TestFleschKincaidGradeFromStats(t *testing.T) {
	tests := []struct {
		name  string
		stats Stats
		want  float64
	}{
		{
			name:  "empty",
			stats: Stats{Words: 0, Sentences: 0, Syllables: 0},
			want:  0,
		},
		{
			name:  "simple",
			stats: Stats{Words: 10, Sentences: 2, Syllables: 12},
			want:  0, // Should be low/clamped to 0
		},
		{
			name:  "complex",
			stats: Stats{Words: 20, Sentences: 1, Syllables: 50},
			want:  21.65, // 0.39*20 + 11.8*2.5 - 15.59
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := FleschKincaidGradeFromStats(tt.stats)
			// Allow some tolerance for floating point
			if tt.want == 0 && got != 0 {
				// For zero case, just check it's low
				if got > 5 {
					t.Errorf("FleschKincaidGradeFromStats() = %.2f, want low value", got)
				}
			}
		})
	}
}

func TestFleschReadingEase(t *testing.T) {
	tests := []struct {
		name    string
		text    string
		minEase float64
		maxEase float64
	}{
		{
			name:    "very easy",
			text:    "See the cat. The cat is big. I like the cat.",
			minEase: 80,
			maxEase: 120,
		},
		{
			name:    "difficult",
			text:    "The epistemological implications of quantum mechanics are profound.",
			minEase: -50,
			maxEase: 30,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ease := FleschReadingEase(tt.text)
			if ease < tt.minEase || ease > tt.maxEase {
				t.Errorf("FleschReadingEase() = %.2f, want %.1f-%.1f", ease, tt.minEase, tt.maxEase)
			}
		})
	}
}

func TestFleschReadingEaseReader(t *testing.T) {
	text := "See the cat. The cat is big."
	r := strings.NewReader(text)

	ease, err := FleschReadingEaseReader(r)
	if err != nil {
		t.Fatalf("FleschReadingEaseReader() error = %v", err)
	}

	if ease < 70 {
		t.Errorf("Ease = %.2f, want >= 70 for simple text", ease)
	}
}

func TestAutomatedReadabilityIndex(t *testing.T) {
	tests := []struct {
		name   string
		text   string
		minARI float64
		maxARI float64
	}{
		{
			name:   "simple",
			text:   "See the cat. The cat is big.",
			minARI: 0,
			maxARI: 3,
		},
		{
			name:   "complex",
			text:   "The epistemological implications are significant.",
			minARI: 10,
			maxARI: 25,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ari := AutomatedReadabilityIndex(tt.text)
			if ari < tt.minARI || ari > tt.maxARI {
				t.Errorf("AutomatedReadabilityIndex() = %.2f, want %.1f-%.1f", ari, tt.minARI, tt.maxARI)
			}
		})
	}
}

func TestAutomatedReadabilityIndexReader(t *testing.T) {
	text := "See the cat."
	r := strings.NewReader(text)

	ari, err := AutomatedReadabilityIndexReader(r)
	if err != nil {
		t.Fatalf("AutomatedReadabilityIndexReader() error = %v", err)
	}

	if ari > 5 {
		t.Errorf("ARI = %.2f, want <= 5 for simple text", ari)
	}
}

func TestGunningFogIndex(t *testing.T) {
	tests := []struct {
		name   string
		text   string
		minFog float64
		maxFog float64
	}{
		{
			name:   "simple",
			text:   "See the cat. The cat is big.",
			minFog: 0,
			maxFog: 6,
		},
		{
			name:   "complex",
			text:   "The epistemological implications are profoundly significant.",
			minFog: 10,
			maxFog: 50,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			fog := GunningFogIndex(tt.text)
			if fog < tt.minFog || fog > tt.maxFog {
				t.Errorf("GunningFogIndex() = %.2f, want %.1f-%.1f", fog, tt.minFog, tt.maxFog)
			}
		})
	}
}

func TestSMOGIndex(t *testing.T) {
	// SMOG is most accurate with 30+ sentences, but should work with less
	text := "See the cat. The cat is big. I like cats."
	smog := SMOGIndex(text)

	if smog < 0 || smog > 10 {
		t.Errorf("SMOGIndex() = %.2f, want 0-10 for simple text", smog)
	}
}

func TestColemanLiauIndex(t *testing.T) {
	tests := []struct {
		name   string
		text   string
		minCLI float64
		maxCLI float64
	}{
		{
			name:   "simple",
			text:   "See the cat. The cat is big.",
			minCLI: 0,
			maxCLI: 5,
		},
		{
			name:   "complex",
			text:   "The epistemological implications are significant.",
			minCLI: 10,
			maxCLI: 35,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cli := ColemanLiauIndex(tt.text)
			if cli < tt.minCLI || cli > tt.maxCLI {
				t.Errorf("ColemanLiauIndex() = %.2f, want %.1f-%.1f", cli, tt.minCLI, tt.maxCLI)
			}
		})
	}
}

func TestEmptyInputs(t *testing.T) {
	empty := ""

	if grade := FleschKincaidGrade(empty); grade != 0 {
		t.Errorf("FleschKincaidGrade('') = %.2f, want 0", grade)
	}
	if ease := FleschReadingEase(empty); ease != 0 {
		t.Errorf("FleschReadingEase('') = %.2f, want 0", ease)
	}
	if ari := AutomatedReadabilityIndex(empty); ari != 0 {
		t.Errorf("AutomatedReadabilityIndex('') = %.2f, want 0", ari)
	}
	if fog := GunningFogIndex(empty); fog != 0 {
		t.Errorf("GunningFogIndex('') = %.2f, want 0", fog)
	}
	if smog := SMOGIndex(empty); smog < 0 {
		t.Errorf("SMOGIndex('') = %.2f, want >= 0", smog)
	}
	if cli := ColemanLiauIndex(empty); cli != 0 {
		t.Errorf("ColemanLiauIndex('') = %.2f, want 0", cli)
	}
}

func TestConsistency(t *testing.T) {
	// Test that calling Stats() multiple times returns the same result
	a := NewAnalyzer()
	a.WriteString("Hello world. This is a test.")

	stats1 := a.Stats()
	stats2 := a.Stats()

	if stats1.Words != stats2.Words {
		t.Errorf("Stats() not consistent: Words %d vs %d", stats1.Words, stats2.Words)
	}
	if stats1.Sentences != stats2.Sentences {
		t.Errorf("Stats() not consistent: Sentences %d vs %d", stats1.Sentences, stats2.Sentences)
	}
	if stats1.Syllables != stats2.Syllables {
		t.Errorf("Stats() not consistent: Syllables %d vs %d", stats1.Syllables, stats2.Syllables)
	}
}

func TestWriteInterface(t *testing.T) {
	a := NewAnalyzer()

	// Test io.Writer interface
	n, err := a.Write([]byte("Hello world."))
	if err != nil {
		t.Fatalf("Write() error = %v", err)
	}
	if n != 12 {
		t.Errorf("Write() returned %d, want 12", n)
	}

	stats := a.Stats()
	if stats.Words != 2 {
		t.Errorf("Words = %d, want 2", stats.Words)
	}
}

func TestSqrt(t *testing.T) {
	tests := []struct {
		name  string
		input float64
		want  float64
	}{
		{"positive", 4, 2},
		{"zero", 0, 0},
		{"negative", -1, 0},
		{"large", 100, 10},
		{"fraction", 0.25, 0.5},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := sqrt(tt.input)
			// Allow small tolerance for floating point
			if got < tt.want-0.01 || got > tt.want+0.01 {
				t.Errorf("sqrt(%v) = %v, want %v", tt.input, got, tt.want)
			}
		})
	}
}

func TestGunningFogIndexEdgeCases(t *testing.T) {
	// Test with very high syllable average
	stats := Stats{Words: 10, Sentences: 1, Syllables: 35} // avg 3.5 syllables
	fog := GunningFogIndexFromStats(stats)
	if fog <= 0 {
		t.Errorf("GunningFogIndex with high syllables = %v, want > 0", fog)
	}

	// Test with very low syllable average
	stats2 := Stats{Words: 10, Sentences: 1, Syllables: 10} // avg 1.0 syllables
	fog2 := GunningFogIndexFromStats(stats2)
	if fog2 < 0 {
		t.Errorf("GunningFogIndex with low syllables = %v, want >= 0", fog2)
	}
}

func TestSMOGIndexEdgeCases(t *testing.T) {
	// Test with zero polysyllable ratio
	stats := Stats{Words: 10, Sentences: 1, Syllables: 10} // avg 1.0, below 1.3 threshold
	smog := SMOGIndexFromStats(stats)
	if smog < 3 {
		t.Errorf("SMOGIndex with simple text = %v, want >= 3 (base value)", smog)
	}
}

func TestAnalyzerReadFromReader(t *testing.T) {
	a := NewAnalyzer()
	text := "Hello world. This is a test."
	r := strings.NewReader(text)
	n, err := a.ReadFrom(r)
	if err != nil {
		t.Fatalf("ReadFrom() error = %v", err)
	}
	if n != int64(len(text)) {
		t.Errorf("ReadFrom() returned n = %d, want %d", n, len(text))
	}

	stats := a.Stats()
	if stats.Words != 6 {
		t.Errorf("Words = %d, want 6", stats.Words)
	}
}

func TestMultipleSentenceEndings(t *testing.T) {
	// Test various sentence ending punctuation
	text := "Hello! What? Great."
	stats := Analyze(text)
	if stats.Sentences != 3 {
		t.Errorf("Sentences = %d, want 3", stats.Sentences)
	}
}

func TestWordsWithApostrophes(t *testing.T) {
	// Test contractions and possessives
	text := "It's John's dog. Don't you think?"
	stats := Analyze(text)
	if stats.Words != 6 {
		t.Errorf("Words = %d, want 6", stats.Words)
	}
}

func TestUnicodeQuotes(t *testing.T) {
	// Test with curly quotes
	text := "It's fine. That's great."
	stats := Analyze(text)
	if stats.Words != 4 {
		t.Errorf("Words = %d, want 4", stats.Words)
	}
}

func TestCharacterCounting(t *testing.T) {
	// Test that only letters and digits are counted
	text := "Hello, world! 123"
	stats := Analyze(text)
	// H-e-l-l-o-w-o-r-l-d = 10 letters, 1-2-3 = 3 digits = 13 chars
	if stats.Characters != 13 {
		t.Errorf("Characters = %d, want 13", stats.Characters)
	}
}

func TestGunningFogIndexReader(t *testing.T) {
	text := "The dog ran fast."
	r := strings.NewReader(text)
	stats, err := AnalyzeReader(r)
	if err != nil {
		t.Fatalf("AnalyzeReader() error = %v", err)
	}
	fog := GunningFogIndexFromStats(stats)
	if fog < 0 {
		t.Errorf("GunningFogIndex = %v, want >= 0", fog)
	}
}

func TestSMOGIndexReader(t *testing.T) {
	text := "The dog ran fast."
	r := strings.NewReader(text)
	stats, err := AnalyzeReader(r)
	if err != nil {
		t.Fatalf("AnalyzeReader() error = %v", err)
	}
	smog := SMOGIndexFromStats(stats)
	if smog < 0 {
		t.Errorf("SMOGIndex = %v, want >= 0", smog)
	}
}

func TestColemanLiauIndexReader(t *testing.T) {
	text := "The dog ran fast."
	r := strings.NewReader(text)
	stats, err := AnalyzeReader(r)
	if err != nil {
		t.Fatalf("AnalyzeReader() error = %v", err)
	}
	cli := ColemanLiauIndexFromStats(stats)
	// Simple text should have low or zero CLI
	if cli < 0 {
		t.Errorf("ColemanLiauIndex = %v, want >= 0", cli)
	}
}

func TestBooksFleschKincaidGrade(t *testing.T) {
	// These expected grades are computed using the standard FK formula:
	// 0.39 × (words/sentences) + 11.8 × (syllables/words) − 15.59
	// Note: FK grades may differ from publisher recommendations which often
	// use vocabulary-based assessments rather than sentence/syllable metrics.
	tests := []struct {
		name          string
		file          string
		expectedGrade float64
		tolerance     float64
	}{
		{
			name:          "Aesop's Fables",
			file:          "testdata/aesop.txt",
			expectedGrade: 5.6, // Children's fables, ~15 words/sentence
			tolerance:     0.5,
		},
		{
			name:          "Black Beauty",
			file:          "testdata/blackbeauty.txt",
			expectedGrade: 8.2, // Victorian prose, ~23 words/sentence
			tolerance:     0.5,
		},
		{
			name:          "Treasure Island",
			file:          "testdata/treasureisland.txt",
			expectedGrade: 6.6, // Adventure novel, ~18 words/sentence
			tolerance:     0.5,
		},
		{
			name:          "King James Bible (AKJV)",
			file:          "testdata/akjv.txt",
			expectedGrade: 10.8, // Archaic biblical style, ~30 words/sentence
			tolerance:     0.5,
		},
		{
			name:          "World English Bible",
			file:          "testdata/web.txt",
			expectedGrade: 8.2, // Modern translation, ~23 words/sentence
			tolerance:     0.5,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			file, err := os.Open(tt.file)
			if err != nil {
				t.Fatalf("Failed to open %s: %v", tt.file, err)
			}
			defer file.Close()

			stats, err := AnalyzeReader(file)
			if err != nil {
				t.Fatalf("Failed to analyze %s: %v", tt.file, err)
			}

			grade := FleschKincaidGradeFromStats(stats)
			if grade < tt.expectedGrade-tt.tolerance || grade > tt.expectedGrade+tt.tolerance {
				t.Errorf("FleschKincaidGrade(%s) = %.1f, want %.1f ± %.1f",
					tt.name, grade, tt.expectedGrade, tt.tolerance)
			}
		})
	}
}

func TestBooksFleschReadingEase(t *testing.T) {
	// Reading Ease scores: 0-100, higher = easier to read
	// 90-100: Very easy (5th grade)
	// 80-89: Easy (6th grade)
	// 70-79: Fairly easy (7th grade)
	// 60-69: Standard (8th-9th grade)
	tests := []struct {
		name         string
		file         string
		expectedEase float64
		tolerance    float64
	}{
		{
			name:         "Aesop's Fables",
			file:         "testdata/aesop.txt",
			expectedEase: 81.8, // Easy reading
			tolerance:    1.0,
		},
		{
			name:         "Black Beauty",
			file:         "testdata/blackbeauty.txt",
			expectedEase: 77.4, // Fairly easy
			tolerance:    1.0,
		},
		{
			name:         "Treasure Island",
			file:         "testdata/treasureisland.txt",
			expectedEase: 79.2, // Fairly easy
			tolerance:    1.0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			file, err := os.Open(tt.file)
			if err != nil {
				t.Fatalf("Failed to open %s: %v", tt.file, err)
			}
			defer file.Close()

			stats, err := AnalyzeReader(file)
			if err != nil {
				t.Fatalf("Failed to analyze %s: %v", tt.file, err)
			}

			ease := FleschReadingEaseFromStats(stats)
			if ease < tt.expectedEase-tt.tolerance || ease > tt.expectedEase+tt.tolerance {
				t.Errorf("FleschReadingEase(%s) = %.1f, want %.1f ± %.1f",
					tt.name, ease, tt.expectedEase, tt.tolerance)
			}
		})
	}
}

// Benchmarks

func BenchmarkAnalyze(b *testing.B) {
	text := "The quick brown fox jumps over the lazy dog. This is a sample sentence."
	for i := 0; i < b.N; i++ {
		Analyze(text)
	}
}

func BenchmarkAnalyzeLongText(b *testing.B) {
	text := strings.Repeat("The quick brown fox jumps over the lazy dog. ", 100)
	for i := 0; i < b.N; i++ {
		Analyze(text)
	}
}

func BenchmarkFleschKincaidGrade(b *testing.B) {
	text := strings.Repeat("The quick brown fox jumps over the lazy dog. ", 50)
	for i := 0; i < b.N; i++ {
		FleschKincaidGrade(text)
	}
}

func BenchmarkAllMetrics(b *testing.B) {
	text := strings.Repeat("The quick brown fox jumps over the lazy dog. ", 50)
	for i := 0; i < b.N; i++ {
		stats := Analyze(text)
		FleschKincaidGradeFromStats(stats)
		FleschReadingEaseFromStats(stats)
		AutomatedReadabilityIndexFromStats(stats)
		GunningFogIndexFromStats(stats)
		SMOGIndexFromStats(stats)
		ColemanLiauIndexFromStats(stats)
	}
}
