package main

import (
	"math/rand"
	"regexp"
	"strings"
	"unicode"
)

// Generator holds a per-run copy of sentence patterns so used ones are removed.
type Generator struct {
	pool [][]string
	rng  *rand.Rand
}

func NewGenerator(seed int64) *Generator {
	pool := make([][]string, len(sentencePatterns))
	for i, group := range sentencePatterns {
		cp := make([]string, len(group))
		copy(cp, group)
		pool[i] = cp
	}
	return &Generator{
		pool: pool,
		rng:  rand.New(rand.NewSource(seed)),
	}
}

func (g *Generator) randomInt(max int) int {
	if max <= 0 {
		return 0
	}
	return g.rng.Intn(max + 1)
}

func (g *Generator) randomWord(typ string) string {
	words := vocab[typ]
	if len(words) == 0 {
		return typ
	}
	return words[g.randomInt(len(words)-1)]
}

func (g *Generator) removeSentenceFromPool(topic, idx int) {
	if idx >= 0 && idx < len(g.pool[topic]) {
		g.pool[topic] = append(g.pool[topic][:idx], g.pool[topic][idx+1:]...)
	}
}

// GenerateSentence picks a random pattern from the given topic, replaces
// placeholders with random vocabulary, and returns a clean sentence.
func (g *Generator) GenerateSentence(topicIndex int) string {
	if len(g.pool[topicIndex]) == 0 {
		return ""
	}

	patternNum := g.randomInt(len(g.pool[topicIndex]) - 1)
	pattern := g.pool[topicIndex][patternNum]

	// insert a space before punctuation so we can split on spaces
	pattern = insertSpaceBeforePunctuation(pattern)
	words := strings.Split(pattern, " ")

	// remove pattern from pool to prevent re-use
	g.removeSentenceFromPool(topicIndex, patternNum)
	if len(g.pool[topicIndex]) == 0 {
		g.pool = append(g.pool[:topicIndex], g.pool[topicIndex+1:]...)
	}

	var sb strings.Builder
	for _, w := range words {
		if _, ok := vocab[w]; ok {
			sb.WriteString(g.randomWord(w))
		} else {
			sb.WriteString(w)
		}
		sb.WriteByte(' ')
	}

	return cleanSentence(sb.String())
}

// GenerateText produces n sentences starting from topicIndex.
// If the topic's pool is exhausted a new random topic is chosen.
func (g *Generator) GenerateText(n, topicIndex int) string {
	var sb strings.Builder
	for i := 0; i < n; i++ {
		if len(g.pool) == 0 {
			break
		}
		if topicIndex >= len(g.pool) {
			topicIndex = g.randomInt(len(g.pool) - 1)
		}
		sb.WriteString(g.GenerateSentence(topicIndex))
		if topicIndex >= len(g.pool) {
			topicIndex = g.randomInt(len(g.pool) - 1)
		}
	}
	return insertSpaceBetweenSentences(sb.String())
}

// ---- string helpers --------------------------------------------------------

var (
	reSpaceBeforePunct = regexp.MustCompile(`([.,;?])`)
	reSpaceBeforeComma = regexp.MustCompile(` ([,\.;?])`)
	reHyphenSpace      = regexp.MustCompile(`- `)
	reQuestionMidSent  = regexp.MustCompile(`\?(\w)`)
	reAWithAn          = regexp.MustCompile(`(^|\W)([Aa]) ([aeiouAEIOU])`)
	reSentenceBoundary = regexp.MustCompile(`([.?])(\w)`)
)

func insertSpaceBeforePunctuation(s string) string {
	return reSpaceBeforePunct.ReplaceAllString(s, " $1")
}

func removeSpacesBeforePunctuation(s string) string {
	return reSpaceBeforeComma.ReplaceAllString(s, "$1")
}

func deleteSpaceAfterHyphen(s string) string {
	return reHyphenSpace.ReplaceAllString(s, "-")
}

func addSpaceAfterQuestionMarks(s string) string {
	return reQuestionMidSent.ReplaceAllString(s, "? $1")
}

func replaceAWithAn(s string) string {
	return reAWithAn.ReplaceAllString(s, "${1}${2}n $3")
}

func insertSpaceBetweenSentences(s string) string {
	return reSentenceBoundary.ReplaceAllString(s, "$1 $2")
}

func capitalizeFirst(s string) string {
	s = strings.TrimSpace(s)
	if s == "" {
		return s
	}
	runes := []rune(s)
	runes[0] = unicode.ToUpper(runes[0])
	return string(runes)
}

func cleanSentence(s string) string {
	s = replaceAWithAn(s)
	s = strings.TrimSpace(s)
	s = capitalizeFirst(s)
	s = removeSpacesBeforePunctuation(s)
	s = deleteSpaceAfterHyphen(s)
	s = addSpaceAfterQuestionMarks(s)
	return s
}
