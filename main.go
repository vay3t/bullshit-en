package main

import (
	"flag"
	"fmt"
	"math/rand"
	"os"
	"strings"
	"time"
)

func main() {
	n := flag.Int("n", 5, "number of sentences to generate")
	t := flag.Int("t", -1, "topic index 0-4 (0=explaining, 1=warnings, 2=future hope, 3=you, 4=history); default: random")
	full := flag.Bool("full", false, "generate a full page (14 sentences across headings and paragraphs)")
	verbose := flag.Bool("verbose", false, "show section labels when used with -full")
	flag.Parse()

	seed := time.Now().UnixNano()
	gen := NewGenerator(seed)

	topicCount := len(sentencePatterns)

	topicIndex := *t
	if topicIndex < 0 || topicIndex >= topicCount {
		topicIndex = rand.New(rand.NewSource(seed)).Intn(topicCount)
	}

	if *full {
		printFullPage(gen, topicCount, seed, *verbose)
		return
	}

	text := gen.GenerateText(*n, topicIndex)
	fmt.Println(text)
}

func printFullPage(gen *Generator, topicCount int, seed int64, verbose bool) {
	rng := rand.New(rand.NewSource(seed + 1))
	randomTopic := func() int { return rng.Intn(topicCount) }
	section := func(label string) {
		if verbose {
			fmt.Printf("=== %s ===\n", label)
		}
	}

	section("HEADING")
	fmt.Println(gen.GenerateText(1, randomTopic()))
	fmt.Println()

	section("SUB-HEADING")
	fmt.Println(gen.GenerateText(2, randomTopic()))
	fmt.Println()

	section("THIRD HEADING")
	fmt.Println(gen.GenerateText(1, randomTopic()))
	fmt.Println()

	for i := 1; i <= 3; i++ {
		if verbose {
			fmt.Printf("=== PARAGRAPH %d ===\n", i)
		}
		fmt.Println(gen.GenerateText(3, randomTopic()))
		fmt.Println()
	}

	section("QUOTE")
	fmt.Println(gen.GenerateText(1, randomTopic()))

	_ = strings.TrimSpace // keep import happy
	_ = os.Args
}
