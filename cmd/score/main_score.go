package main

import (
	"flag"
	"fmt"
	"os"
	"strings"

	"codeberg.org/ilius/go-dict-commons/search_utils"
)

func normalizeQuery(query string) string {
	return strings.ToLower(strings.TrimSpace(query))
}

func scoreFuzzy(query, term string) uint8 {
	query = normalizeQuery(query)
	queryWords := strings.Split(query, " ")
	queryRunes := []rune(query)

	mainWordIndex := 0
	for mainWordIndex < len(queryWords)-1 && queryWords[mainWordIndex] == "*" {
		mainWordIndex++
	}

	minWordCount := 1
	queryWordCount := 0
	for _, word := range queryWords {
		if word == "*" {
			minWordCount++
			continue
		}
		queryWordCount++
	}

	args := &search_utils.ScoreFuzzyArgs{
		Query:          query,
		QueryRunes:     queryRunes,
		QueryMainWord:  []rune(queryWords[mainWordIndex]),
		QueryWordCount: queryWordCount,
		MinWordCount:   minWordCount,
		MainWordIndex:  mainWordIndex,
	}
	buff := make([]uint16, max(len(queryRunes), len([]rune(term)))+1)
	return search_utils.ScoreFuzzy([]string{term}, args, buff)
}

func scoreSimpleFuzzy(query, term string) uint8 {
	query = normalizeQuery(query)
	queryRunes := []rune(query)
	args := &search_utils.ScoreSimpleFuzzyArgs{
		Query:      query,
		QueryRunes: queryRunes,
	}
	buff := make([]uint16, max(len(queryRunes), len([]rune(term)))+1)
	return search_utils.ScoreSimpleFuzzy([]string{term}, args, buff)
}

func calculateScore(mode, query, term string) (uint8, error) {
	switch strings.ToLower(mode) {
	case "", "fuzzy":
		return scoreFuzzy(query, term), nil
	case "simple-fuzzy", "simplefuzzy":
		return scoreSimpleFuzzy(query, term), nil
	case "starts-with", "startwith":
		return search_utils.ScoreStartsWith([]string{term}, normalizeQuery(query)), nil
	case "word-match", "wordmatch":
		return search_utils.ScoreWordMatch([]string{term}, normalizeQuery(query)), nil
	}
	return 0, fmt.Errorf(
		"invalid mode %#v (valid modes: fuzzy, simple-fuzzy, starts-with, word-match)",
		mode,
	)
}

func main() {
	modeFlag := flag.String(
		"mode",  // name
		"fuzzy", // value
		"Scoring mode: fuzzy, simple-fuzzy, starts-with, word-match", // usage
	)
	queryFlag := flag.String(
		"query",        // name
		"",             // value
		"Query string", // usage
	)
	termFlag := flag.String(
		"term",                 // name
		"",                     // value
		"Term string to score", // usage
	)
	flag.Parse()

	if flag.NArg() != 0 {
		fmt.Fprintln(os.Stderr, "unexpected positional arguments")
		flag.Usage()
		os.Exit(2)
	}
	if *queryFlag == "" || *termFlag == "" {
		fmt.Fprintln(os.Stderr, "query and term are required")
		flag.Usage()
		os.Exit(2)
	}

	score, err := calculateScore(*modeFlag, *queryFlag, *termFlag)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(2)
	}
	fmt.Println(score)
}
