package main

import "testing"

func TestCalculateScore(t *testing.T) {
	for _, tc := range []struct {
		mode  string
		query string
		term  string
		score uint8
	}{
		{mode: "", query: "abstract", term: "abstract art", score: 199},
		{mode: "fuzzy", query: "abstract", term: "abstract", score: 200},
		{mode: "fuzzy", query: "gold *", term: "gold leaf", score: 199},
		{mode: "simple-fuzzy", query: "abstract", term: "abstract art", score: 152},
		{mode: "starts-with", query: "abstract", term: "abstract art", score: 196},
		{mode: "word-match", query: "abstract", term: "abstract art", score: 199},
	} {
		score, err := calculateScore(tc.mode, tc.query, tc.term)
		if err != nil {
			t.Fatalf("calculateScore(%#v, %#v, %#v): %v", tc.mode, tc.query, tc.term, err)
		}
		if score != tc.score {
			t.Errorf(
				"calculateScore(%#v, %#v, %#v) = %d, want %d",
				tc.mode,
				tc.query,
				tc.term,
				score,
				tc.score,
			)
		}
	}
}

func TestCalculateScoreInvalidMode(t *testing.T) {
	if _, err := calculateScore("invalid", "abstract", "abstract art"); err == nil {
		t.Fatal("expected error for invalid mode")
	}
}
