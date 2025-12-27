// Example demonstrates the readability package's text analysis capabilities.
package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/acmacalister/readability"
)

func main() {
	// Sample texts of varying complexity
	simpleText := "See the cat. The cat is big. I like cats."
	mediumText := "The quick brown fox jumps over the lazy dog. This sentence contains every letter of the alphabet."
	complexText := "The epistemological implications of quantum mechanical phenomena necessitate a fundamental reconceptualization of classical deterministic paradigms."

	fmt.Println("=== Readability Analysis Demo ===")
	fmt.Println()

	// Analyze each text
	analyzeText("Simple Text", simpleText)
	analyzeText("Medium Text", mediumText)
	analyzeText("Complex Text", complexText)

	// Demonstrate syllable counting
	fmt.Println("=== Syllable Counting ===")
	words := []string{"cat", "beautiful", "algorithm", "encyclopedia"}
	for _, word := range words {
		count := readability.Count(word)
		fmt.Printf("  %s: %d syllables\n", word, count)
	}
	fmt.Println()

	// Demonstrate streaming analysis
	fmt.Println("=== Streaming Analysis ===")
	reader := strings.NewReader("This is a test of the streaming API. It processes text from any io.Reader.")
	stats, err := readability.AnalyzeReader(reader)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}
	fmt.Printf("  Words: %d, Sentences: %d, Syllables: %d\n", stats.Words, stats.Sentences, stats.Syllables)
	fmt.Printf("  Grade Level: %.1f\n", readability.FleschKincaidGradeFromStats(stats))
	fmt.Println()

	// Analyze books from testdata directory
	fmt.Println("=== Book Analysis ===")
	books := []struct {
		name string
		file string
	}{
		{"Aesop's Fables", "aesop.txt"},
		{"Black Beauty", "blackbeauty.txt"},
		{"Treasure Island", "treasureisland.txt"},
		{"King James Bible (AKJV)", "akjv.txt"},
		{"World English Bible", "web.txt"},
	}

	for _, book := range books {
		analyzeBook(book.name, filepath.Join("..", "testdata", book.file))
	}

	// Demonstrate the Analyzer for incremental processing
	fmt.Println("=== Incremental Analysis ===")
	analyzer := readability.NewAnalyzer()
	chunks := []string{
		"First chunk of text. ",
		"Second chunk arrives later. ",
		"Final chunk completes the analysis.",
	}
	for i, chunk := range chunks {
		analyzer.WriteString(chunk)
		fmt.Printf("  After chunk %d: %d words\n", i+1, analyzer.Stats().Words)
	}
	fmt.Println()
}

func analyzeText(name, text string) {
	fmt.Printf("--- %s ---\n", name)
	fmt.Printf("Text: %q\n", truncate(text, 60))

	// Get all stats at once for efficiency
	stats := readability.Analyze(text)

	fmt.Printf("Stats: %d words, %d sentences, %d syllables, %d characters\n",
		stats.Words, stats.Sentences, stats.Syllables, stats.Characters)

	// Calculate all metrics from the same stats
	fmt.Printf("Flesch-Kincaid Grade: %.1f\n", readability.FleschKincaidGradeFromStats(stats))
	fmt.Printf("Flesch Reading Ease:  %.1f\n", readability.FleschReadingEaseFromStats(stats))
	fmt.Printf("Automated Readability Index: %.1f\n", readability.AutomatedReadabilityIndexFromStats(stats))
	fmt.Printf("Gunning Fog Index:    %.1f\n", readability.GunningFogIndexFromStats(stats))
	fmt.Printf("SMOG Index:           %.1f\n", readability.SMOGIndexFromStats(stats))
	fmt.Printf("Coleman-Liau Index:   %.1f\n", readability.ColemanLiauIndexFromStats(stats))
	fmt.Println()
}

func analyzeBook(name, path string) {
	fmt.Printf("--- %s ---\n", name)

	file, err := os.Open(path)
	if err != nil {
		fmt.Fprintf(os.Stderr, "  Error opening %s: %v\n", path, err)
		return
	}
	defer file.Close()

	stats, err := readability.AnalyzeReader(file)
	if err != nil {
		fmt.Fprintf(os.Stderr, "  Error analyzing %s: %v\n", path, err)
		return
	}

	fmt.Printf("  Words: %d, Sentences: %d, Syllables: %d\n",
		stats.Words, stats.Sentences, stats.Syllables)
	fmt.Printf("  Flesch-Kincaid Grade: %.1f\n", readability.FleschKincaidGradeFromStats(stats))
	fmt.Printf("  Flesch Reading Ease:  %.1f\n", readability.FleschReadingEaseFromStats(stats))
	fmt.Println()
}

func truncate(s string, maxLen int) string {
	if len(s) <= maxLen {
		return s
	}
	return s[:maxLen-3] + "..."
}
