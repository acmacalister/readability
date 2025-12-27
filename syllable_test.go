package readability

import (
	"strings"
	"testing"
)

func TestCountSingleWords(t *testing.T) {
	tests := []struct {
		word     string
		expected int
	}{
		// One syllable
		{"the", 1},
		{"cat", 1},
		{"dog", 1},
		{"run", 1},
		{"jump", 1},
		{"thought", 1},
		{"through", 1},
		{"strength", 1},
		{"queue", 1},
		{"pulse", 1},

		// Two syllables
		{"hello", 2},
		{"water", 2},
		{"running", 2},
		{"happy", 2},
		{"mother", 2},
		{"people", 2},
		{"maybe", 2},
		{"jukebox", 2},
		{"naive", 2},

		// Three syllables
		{"beautiful", 3},
		{"syllable", 3},
		{"important", 3},
		{"recipe", 3},
		{"karate", 3},
		{"machete", 3},
		{"tamale", 3},
		{"coyote", 3},

		// Four syllables
		{"algorithm", 4},
		{"catastrophe", 4},
		{"apostrophe", 4},
		{"guacamole", 4},
		{"yosemite", 4},
		{"epitome", 4},
		{"hyperbole", 4},
		{"hermione", 4},

		// Five+ syllables
		{"aborigine", 5},
		{"unbelievable", 5},
		{"encyclopedia", 6},
	}

	for _, tt := range tests {
		t.Run(tt.word, func(t *testing.T) {
			got := Count(tt.word)
			if got != tt.expected {
				t.Errorf("Count(%q) = %d, want %d", tt.word, got, tt.expected)
			}
		})
	}
}

func TestCountProblematicWords(t *testing.T) {
	// All words in the problematic map should return correct values
	for word, expected := range problematic {
		t.Run(word, func(t *testing.T) {
			got := Count(word)
			if got != expected {
				t.Errorf("Count(%q) = %d, want %d", word, got, expected)
			}
		})
	}
}

func TestCountSilentE(t *testing.T) {
	tests := []struct {
		word     string
		expected int
	}{
		{"make", 1},
		{"made", 1},
		{"take", 1},
		{"love", 1},
		{"have", 1},
		{"come", 1},
		{"some", 1},
		{"give", 1},
		{"live", 1},
		{"time", 1},
		{"like", 1},
		{"write", 1},
		{"these", 1},
	}

	for _, tt := range tests {
		t.Run(tt.word, func(t *testing.T) {
			got := Count(tt.word)
			if got != tt.expected {
				t.Errorf("Count(%q) = %d, want %d", tt.word, got, tt.expected)
			}
		})
	}
}

func TestCountEdEndings(t *testing.T) {
	tests := []struct {
		word     string
		expected int
	}{
		// -ed doesn't add syllable after most consonants
		{"jumped", 1},
		{"walked", 1},
		{"talked", 1},
		{"worked", 1},
		{"helped", 1},
		{"asked", 1},
		{"finished", 2},
		{"started", 2},

		// -ed adds syllable after t/d
		{"wanted", 2},
		{"needed", 2},
		{"started", 2},
		{"decided", 3},
		{"created", 3},
	}

	for _, tt := range tests {
		t.Run(tt.word, func(t *testing.T) {
			got := Count(tt.word)
			if got != tt.expected {
				t.Errorf("Count(%q) = %d, want %d", tt.word, got, tt.expected)
			}
		})
	}
}

func TestCountEsEndings(t *testing.T) {
	tests := []struct {
		word     string
		expected int
	}{
		// -es adds syllable after sibilants
		{"boxes", 2},
		{"wishes", 2},
		{"watches", 2},
		{"classes", 2},
		{"buzzes", 2},

		// -es doesn't add syllable otherwise
		{"makes", 1},
		{"takes", 1},
		{"loves", 1},
		{"gives", 1},
	}

	for _, tt := range tests {
		t.Run(tt.word, func(t *testing.T) {
			got := Count(tt.word)
			if got != tt.expected {
				t.Errorf("Count(%q) = %d, want %d", tt.word, got, tt.expected)
			}
		})
	}
}

func TestCountCompoundVowels(t *testing.T) {
	tests := []struct {
		word     string
		expected int
	}{
		// Diphthongs that count as one
		{"beautiful", 3}, // eau = 1
		{"bead", 1},
		{"boat", 1},
		{"brain", 1},

		// Vowel pairs that count as two
		{"idea", 3},
		{"piano", 3},
		{"radio", 3},
		{"video", 3},
		{"create", 2},
		{"react", 2},
		{"neon", 2},
		{"lion", 2},
	}

	for _, tt := range tests {
		t.Run(tt.word, func(t *testing.T) {
			got := Count(tt.word)
			if got != tt.expected {
				t.Errorf("Count(%q) = %d, want %d", tt.word, got, tt.expected)
			}
		})
	}
}

func TestCountSentences(t *testing.T) {
	tests := []struct {
		sentence string
		expected int
	}{
		{"The quick brown fox jumps over the lazy dog.", 11},
		{"Hello world.", 3},
		{"I am happy.", 4},
		{"See the cat. The cat is big.", 7},
	}

	for _, tt := range tests {
		name := tt.sentence
		if len(name) > 20 {
			name = name[:20]
		}
		t.Run(name, func(t *testing.T) {
			got := Count(tt.sentence)
			if got != tt.expected {
				t.Errorf("Count(%q) = %d, want %d", tt.sentence, got, tt.expected)
			}
		})
	}
}

func TestCountReader(t *testing.T) {
	tests := []struct {
		name     string
		text     string
		expected int
	}{
		{"simple", "The quick brown fox.", 4},
		{"multiline", "Hello world.\nThis is a test.", 7},
		{"empty", "", 0},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := strings.NewReader(tt.text)
			got, err := CountReader(r)
			if err != nil {
				t.Fatalf("CountReader() error = %v", err)
			}
			if got != tt.expected {
				t.Errorf("CountReader(%q) = %d, want %d", tt.text, got, tt.expected)
			}
		})
	}
}

func TestCounterStreaming(t *testing.T) {
	c := NewCounter()

	// Simulate streaming in chunks
	chunks := []string{
		"The quick ",
		"brown fox ",
		"jumps over ",
		"the lazy dog.",
	}

	for _, chunk := range chunks {
		c.WriteString(chunk)
	}

	got := c.Total()
	expected := 11

	if got != expected {
		t.Errorf("Counter streaming = %d, want %d", got, expected)
	}
}

func TestCounterReset(t *testing.T) {
	c := NewCounter()
	c.WriteString("Hello world")
	first := c.Total()

	c.Reset()
	c.WriteString("Test")
	second := c.Total()

	if first != 3 {
		t.Errorf("First count = %d, want 3", first)
	}
	if second != 1 {
		t.Errorf("Second count after reset = %d, want 1", second)
	}
}

func TestCountEdgeCases(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected int
	}{
		{"empty", "", 0},
		{"single letter", "a", 1},
		{"single letter I", "I", 1},
		{"two letters", "an", 1},
		{"numbers only", "123", 0},
		{"punctuation only", "...", 0},
		{"mixed", "Hello, world! 123", 3},
		{"apostrophe", "don't", 1},
		{"hyphenated", "self-aware", 3},
		{"unicode accents", "café", 2},
		{"all caps", "HELLO", 2},
		{"mixed case", "HeLLo", 2},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := Count(tt.input)
			if got != tt.expected {
				t.Errorf("Count(%q) = %d, want %d", tt.input, got, tt.expected)
			}
		})
	}
}

func TestCountPrefixesSuffixes(t *testing.T) {
	tests := []struct {
		word     string
		expected int
	}{
		// Prefixes
		{"unhappy", 3},
		{"preview", 2},
		{"discover", 3},
		{"international", 5},
		{"underwater", 4},
		{"microwave", 3},

		// Suffixes
		{"happiness", 3},
		{"movement", 2},
		{"friendship", 3},
		{"wonderful", 3},
		{"careless", 2},
	}

	for _, tt := range tests {
		t.Run(tt.word, func(t *testing.T) {
			got := Count(tt.word)
			if got != tt.expected {
				t.Errorf("Count(%q) = %d, want %d", tt.word, got, tt.expected)
			}
		})
	}
}

func TestSingularize(t *testing.T) {
	tests := []struct {
		plural   string
		singular string
	}{
		{"cats", "cat"},
		{"dogs", "dog"},
		{"boxes", "box"},
		{"wishes", "wish"},
		{"babies", "baby"},
		{"cities", "city"},
		{"glasses", "glass"}, // should not change
	}

	for _, tt := range tests {
		t.Run(tt.plural, func(t *testing.T) {
			got := singularize(tt.plural)
			if got != tt.singular {
				t.Errorf("singularize(%q) = %q, want %q", tt.plural, got, tt.singular)
			}
		})
	}
}

func TestCounterWrite(t *testing.T) {
	c := NewCounter()

	// Test io.Writer interface
	n, err := c.Write([]byte("Hello world"))
	if err != nil {
		t.Fatalf("Write() error = %v", err)
	}
	if n != 11 {
		t.Errorf("Write() returned %d, want 11", n)
	}

	if got := c.Total(); got != 3 {
		t.Errorf("Total() = %d, want 3", got)
	}
}

func TestNormalizeRune(t *testing.T) {
	tests := []struct {
		input rune
		want  rune
	}{
		{'à', 'a'}, {'á', 'a'}, {'â', 'a'}, {'ã', 'a'}, {'ä', 'a'}, {'å', 'a'},
		{'æ', 'a'},
		{'ç', 'c'},
		{'è', 'e'}, {'é', 'e'}, {'ê', 'e'}, {'ë', 'e'},
		{'ì', 'i'}, {'í', 'i'}, {'î', 'i'}, {'ï', 'i'},
		{'ñ', 'n'},
		{'ò', 'o'}, {'ó', 'o'}, {'ô', 'o'}, {'õ', 'o'}, {'ö', 'o'},
		{'ù', 'u'}, {'ú', 'u'}, {'û', 'u'}, {'ü', 'u'},
		{'ý', 'y'}, {'ÿ', 'y'},
		{'a', 0}, // regular letter returns 0
		{'z', 0},
	}

	for _, tt := range tests {
		got := normalizeRune(tt.input)
		if got != tt.want {
			t.Errorf("normalizeRune(%q) = %q, want %q", tt.input, got, tt.want)
		}
	}
}

func TestSyllablePatterns(t *testing.T) {
	tests := []struct {
		word     string
		expected int
	}{
		// Test -ism, -asm patterns
		{"organism", 4},
		{"enthusiasm", 4},

		// Test -thm patterns
		{"algorithm", 4},
		{"rhythm", 2},

		// Test -ier, -iest patterns
		{"happier", 3},
		{"happiest", 3},

		// Test -eo- patterns
		{"stereo", 2},
		{"neon", 2},

		// Test -ia- patterns in middle
		{"diana", 3},
		{"variable", 4},

		// Test -iu- patterns
		{"stadium", 3},
		{"medium", 3},

		// Test -ua- patterns
		{"actual", 3},
		{"gradual", 3},

		// Test -uo- patterns
		{"duo", 2},

		// Test -ii- patterns
		{"radii", 3},

		// Test -uu- patterns
		{"vacuum", 3},

		// Test -dea- patterns
		{"ideal", 4},

		// Test -real- patterns
		{"unreal", 4},
		{"reality", 5},

		// Test -ience, -ient patterns
		{"science", 3},
		{"patient", 3},

		// Test -uity patterns
		{"continuity", 5},

		// Test -uous patterns
		{"continuous", 6},
		{"ambiguous", 6},

		// Test -eum, -eal patterns
		{"museum", 3},
		{"cereal", 4},

		// Test triple vowel patterns
		{"sequoia", 4},

		// Test -cia, -tia patterns
		{"special", 1},
		{"initial", 2},

		// Test -cial, -tial patterns
		{"partial", 1},

		// Test -eous, -ious patterns
		{"gorgeous", 2},
		{"delicious", 3},

		// Test -gue, -que patterns
		{"league", 1},
		{"unique", 2},

		// Test eau patterns
		{"bureau", 1},

		// Test -tion, -sion patterns
		{"nation", 1},
		{"vision", 1},

		// Test awe patterns
		{"awesome", 2},
		{"awed", 1},

		// Test -giu- pattern
		{"anguish", 2},

		// Test uai pattern
		{"quail", 1},

		// Test -sia$ pattern
		{"asia", 1},
		{"amnesia", 2},
	}

	for _, tt := range tests {
		t.Run(tt.word, func(t *testing.T) {
			got := Count(tt.word)
			if got != tt.expected {
				t.Errorf("Count(%q) = %d, want %d", tt.word, got, tt.expected)
			}
		})
	}
}

func TestAffixStripping(t *testing.T) {
	tests := []struct {
		word     string
		expected int
	}{
		// Triple syllable suffixes
		{"biology", 4},
		{"technology", 4},
		{"psychology", 4},

		// Double syllable prefixes
		{"counteract", 3},
		{"hyperactive", 4},
		{"infrastructure", 4},
		{"ultraviolet", 5},
		{"semicircle", 4},
		{"microscope", 3},
		{"megabyte", 3},
		{"kilogram", 3},
		{"picosecond", 4},
		{"nanosecond", 4},
		{"macroscopic", 4},
		{"diameter", 4},

		// Double syllable suffixes
		{"carefully", 3},
		{"strawberry", 3},
		{"businesswoman", 5},

		// -ying, -eeing endings
		{"studying", 4},
		{"seeing", 3},

		// Single syllable prefixes
		{"forewarn", 2},
		{"software", 2},
		{"nonsense", 3},
		{"outpost", 2},
		{"postwar", 2},
		{"subway", 2},
		{"preschool", 2},
		{"proactive", 3},
		{"dislike", 2},
		{"mistake", 2},

		// Single syllable suffixes
		{"kindness", 2},
		{"government", 3},
		{"leadership", 3},
		{"backward", 2},
		{"clockwise", 2},
		{"lifelike", 2},
		{"homeless", 2},
		{"hopeful", 2},
	}

	for _, tt := range tests {
		t.Run(tt.word, func(t *testing.T) {
			got := Count(tt.word)
			if got != tt.expected {
				t.Errorf("Count(%q) = %d, want %d", tt.word, got, tt.expected)
			}
		})
	}
}

// Benchmarks

func BenchmarkCount(b *testing.B) {
	text := "The quick brown fox jumps over the lazy dog."
	for i := 0; i < b.N; i++ {
		Count(text)
	}
}

func BenchmarkCountLongText(b *testing.B) {
	// Simulate a paragraph
	text := strings.Repeat("The quick brown fox jumps over the lazy dog. ", 100)
	for i := 0; i < b.N; i++ {
		Count(text)
	}
}

func BenchmarkCountReader(b *testing.B) {
	text := strings.Repeat("The quick brown fox jumps over the lazy dog. ", 100)
	for i := 0; i < b.N; i++ {
		r := strings.NewReader(text)
		CountReader(r)
	}
}

func BenchmarkCountWord(b *testing.B) {
	words := []string{"algorithm", "beautiful", "catastrophe", "encyclopedia"}
	for i := 0; i < b.N; i++ {
		for _, word := range words {
			countWord(word)
		}
	}
}
