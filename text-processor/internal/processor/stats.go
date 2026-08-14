package processor

import (
	"fmt"
	"sort"
	"strings"
	"unicode"

	"text-processor/internal/model"
)

type StatsProcessor struct {
	minWordLength int
	maxWordLength int
	stopWords     map[string]bool
}

func NewStatsProcessor() *StatsProcessor {
	return &StatsProcessor{
		minWordLength: 1,
		maxWordLength: 100,
		stopWords: map[string]bool{
			"the": true, "a": true, "an": true, "is": true, "are": true,
			"was": true, "were": true, "be": true, "been": true, "being": true,
			"have": true, "has": true, "had": true, "do": true, "does": true,
			"did": true, "will": true, "would": true, "shall": true, "should": true,
			"may": true, "might": true, "can": true, "could": true, "to": true,
			"of": true, "in": true, "for": true, "on": true, "with": true,
			"at": true, "by": true, "from": true, "as": true, "into": true,
			"through": true, "during": true, "before": true, "after": true, "above": true,
			"below": true, "between": true, "and": true, "but": true, "or": true,
			"nor": true, "not": true, "so": true, "yet": true, "both": true,
			"either": true, "neither": true, "each": true, "every": true, "all": true,
			"any": true, "few": true, "more": true, "most": true, "other": true,
			"some": true, "such": true, "no": true, "only": true, "own": true,
			"same": true, "than": true, "too": true, "very": true, "just": true,
		},
	}
}

func (sp *StatsProcessor) CountWords(text string, topN int) (*model.StatsResponse, error) {
	if text == "" {
		return &model.StatsResponse{
			Frequencies: []model.WordFrequency{},
			TotalWords:  0,
			UniqueWords: 0,
		}, nil
	}

	if topN <= 0 {
		topN = 10
	}

	words := sp.tokenize(text)
	freqMap := make(map[string]int)
	totalWords := 0

	for _, word := range words {
		if !sp.isValidWord(word) {
			continue
		}
		if sp.stopWords[strings.ToLower(word)] {
			continue
		}
		freqMap[strings.ToLower(word)]++
		totalWords++
	}

	freqList := make([]model.WordFrequency, 0, len(freqMap))
	for word, count := range freqMap {
		freqList = append(freqList, model.WordFrequency{
			Word:  word,
			Count: count,
		})
	}

	sort.Slice(freqList, func(i, j int) bool {
		if freqList[i].Count != freqList[j].Count {
			return freqList[i].Count > freqList[j].Count
		}
		return freqList[i].Word < freqList[j].Word
	})

	if topN > len(freqList) {
		topN = len(freqList)
	}

	return &model.StatsResponse{
		Frequencies: freqList[:topN],
		TotalWords:  totalWords,
		UniqueWords: len(freqMap),
	}, nil
}

func (sp *StatsProcessor) tokenize(text string) []string {
	var words []string
	var currentWord strings.Builder

	for _, r := range text {
		if unicode.IsLetter(r) || unicode.IsDigit(r) || r == '\'' || r == '-' {
			currentWord.WriteRune(r)
		} else {
			if currentWord.Len() > 0 {
				words = append(words, currentWord.String())
				currentWord.Reset()
			}
		}
	}
	if currentWord.Len() > 0 {
		words = append(words, currentWord.String())
	}

	return words
}

func (sp *StatsProcessor) isValidWord(word string) bool {
	if len(word) < sp.minWordLength {
		return false
	}
	if len(word) > sp.maxWordLength {
		return false
	}
	hasLetter := false
	for _, r := range word {
		if unicode.IsLetter(r) {
			hasLetter = true
			break
		}
	}
	return hasLetter
}

func (sp *StatsProcessor) CountAllWords(text string) int {
	words := sp.tokenize(text)
	count := 0
	for _, word := range words {
		if sp.isValidWord(word) && !sp.stopWords[strings.ToLower(word)] {
			count++
		}
	}
	return count
}

func (sp *StatsProcessor) CountUniqueWords(text string) int {
	words := sp.tokenize(text)
	seen := make(map[string]bool)
	for _, word := range words {
		if sp.isValidWord(word) && !sp.stopWords[strings.ToLower(word)] {
			seen[strings.ToLower(word)] = true
		}
	}
	return len(seen)
}

func (sp *StatsProcessor) GetTopWords(text string, n int) ([]model.WordFrequency, error) {
	resp, err := sp.CountWords(text, n)
	if err != nil {
		return nil, err
	}
	return resp.Frequencies, nil
}

type TextAnalyzer struct {
	processor *StatsProcessor
}

func NewTextAnalyzer() *TextAnalyzer {
	return &TextAnalyzer{processor: NewStatsProcessor()}
}

func (ta *TextAnalyzer) Analyze(text string) map[string]interface{} {
	words := ta.processor.tokenize(text)
	charCount := len(text)
	lineCount := strings.Count(text, "\n") + 1
	wordCount := len(words)

	result := make(map[string]interface{})
	result["characters"] = charCount
	result["lines"] = lineCount
	result["words"] = wordCount
	result["unique_words"] = ta.processor.CountUniqueWords(text)

	return result
}

func (ta *TextAnalyzer) CharacterCount(text string) int {
	return len(text)
}

func (ta *TextAnalyzer) LineCount(text string) int {
	if text == "" {
		return 0
	}
	return strings.Count(text, "\n") + 1
}

func (ta *TextAnalyzer) WordCount(text string) int {
	return ta.processor.CountAllWords(text)
}

func (ta *TextAnalyzer) SentenceCount(text string) int {
	if text == "" {
		return 0
	}
	count := 0
	for _, r := range text {
		if r == '.' || r == '!' || r == '?' || r == '。' || r == '！' || r == '？' {
			count++
		}
	}
	if count == 0 {
		return 1
	}
	return count
}

func (ta *TextAnalyzer) ParagraphCount(text string) int {
	if text == "" {
		return 0
	}
	paragraphs := strings.Split(text, "\n\n")
	return len(paragraphs)
}

func (ta *TextAnalyzer) LongestWord(text string) string {
	words := ta.processor.tokenize(text)
	longest := ""
	for _, word := range words {
		if len(word) > len(longest) {
			longest = word
		}
	}
	return longest
}

func (ta *TextAnalyzer) MostCommonWord(text string) (string, error) {
	freqs, err := ta.processor.GetTopWords(text, 1)
	if err != nil {
		return "", err
	}
	if len(freqs) == 0 {
		return "", fmt.Errorf("no words found")
	}
	return freqs[0].Word, nil
}