package services

import (
	"regexp"
	"strconv"
	"strings"
)

var (
	longerThanRegex      = regexp.MustCompile(`(?:longer|more)\s+than\s+(\d+)`)
	atLeastRegex         = regexp.MustCompile(`at\s+least\s+(\d+)`)
	shorterThanRegex     = regexp.MustCompile(`(?:shorter|less)\s+than\s+(\d+)`)
	atMostRegex          = regexp.MustCompile(`at\s+most\s+(\d+)`)
	betweenRegex         = regexp.MustCompile(`between\s+(\d+)\s+and\s+(\d+)`)
	exactlyRegex         = regexp.MustCompile(`exactly\s+(\d+)`)
	singleWordRegex      = regexp.MustCompile(`\bsingle\s+word\b`)
	twoWordsRegex        = regexp.MustCompile(`two\s+words?`)
	threeWordsRegex      = regexp.MustCompile(`three\s+words?`)
	numberWordMatchRegex = regexp.MustCompile(`(\d+)\s+words?`)
	letterMatchRegex     = regexp.MustCompile(`contain(?:s|ing)?\s+(?:the\s+)?letter\s+([a-z])`)
	charMatchRegex       = regexp.MustCompile(`contain(?:s|ing)?\s+([a-z])(?:\s|$)`)
	withLetterMatchRegex = regexp.MustCompile(`with\s+(?:the\s+)?letter\s+([a-z])`)
	firstVowelRegex      = regexp.MustCompile(`\bfirst\s+vowel\b`)
	lastVowelRegex       = regexp.MustCompile(`\blast\s+vowel\b`)
	vowelRegex           = regexp.MustCompile(`\ba\s+vowel\b`)
)

func ParseNaturalLanguage(query string) (*NLStringFilters, error) {
	query = strings.ToLower(query)

	isPalindrome := containsPalindromeKeyword(query)

	lengthConstraints := parseLengthConstraints(query)

	wordCountPtr := parseWordCount(query)

	containsWordPtr := parseContainsCharacter(query)

	var palindromePtr *bool
	if isPalindrome {
		palindromePtr = &isPalindrome
	}

	return &NLStringFilters{
		Original: query,
		ParsedFilters: StringFilters{
			IsPalindrome:      palindromePtr,
			MinLength:         lengthConstraints.MinLength,
			MaxLength:         lengthConstraints.MaxLength,
			WordCount:         wordCountPtr,
			ContainsCharacter: containsWordPtr,
		},
	}, nil
}

func containsPalindromeKeyword(query string) bool {
	palindromeKeywords := []string{
		"palindrome",
		"palindromic",
		"palindromes",
		"reads the same backwards",
		"same forwards and backwards",
	}

	for _, keyword := range palindromeKeywords {
		if strings.Contains(query, keyword) {
			return true
		}
	}
	return false
}

func parseLengthConstraints(query string) LengthConstraintResponse {
	var minLength *int
	var maxLength *int

	if match := longerThanRegex.FindStringSubmatch(query); len(match) > 1 {
		if val, err := strconv.Atoi(match[1]); err == nil {
			v := val + 1
			minLength = &v
		}
	}

	if match := atLeastRegex.FindStringSubmatch(query); len(match) > 1 {
		if val, err := strconv.Atoi(match[1]); err == nil {
			minLength = &val
		}
	}

	if match := shorterThanRegex.FindStringSubmatch(query); len(match) > 1 {
		if val, err := strconv.Atoi(match[1]); err == nil {
			v := val - 1
			maxLength = &v
		}
	}

	if match := atMostRegex.FindStringSubmatch(query); len(match) > 1 {
		if val, err := strconv.Atoi(match[1]); err == nil {
			maxLength = &val
		}
	}

	if match := betweenRegex.FindStringSubmatch(query); len(match) > 2 {
		if minVal, err1 := strconv.Atoi(match[1]); err1 == nil {
			if maxVal, err2 := strconv.Atoi(match[2]); err2 == nil {
				minLength = &minVal
				maxLength = &maxVal
			}
		}
	}

	if match := exactlyRegex.FindStringSubmatch(query); len(match) > 1 {
		if val, err := strconv.Atoi(match[1]); err == nil {
			minLength = &val
			maxLength = &val
		}
	}

	return LengthConstraintResponse{
		MinLength: minLength,
		MaxLength: maxLength,
	}
}

func parseWordCount(query string) *int {
	query = strings.ToLower(query)

	if singleWordRegex.MatchString(query) {
		v := 1
		return &v
	}

	if twoWordsRegex.MatchString(query) {
		v := 2
		return &v
	}

	if threeWordsRegex.MatchString(query) {
		v := 3
		return &v
	}

	if match := numberWordMatchRegex.FindStringSubmatch(query); len(match) > 1 {
		if val, err := strconv.Atoi(match[1]); err == nil {
			return &val
		}
	}

	wordNumberMap := map[string]int{
		"one":   1,
		"two":   2,
		"three": 3,
		"four":  4,
		"five":  5,
		"six":   6,
		"seven": 7,
		"eight": 8,
		"nine":  9,
		"ten":   10,
	}

	for word, count := range wordNumberMap {
		if strings.Contains(query, word+" word") || strings.Contains(query, word+" words") {
			v := count
			return &v
		}
	}
	return nil
}

func parseContainsCharacter(query string) *string {
	query = strings.ToLower(query)

	if match := letterMatchRegex.FindStringSubmatch(query); len(match) > 1 {
		return &match[1]
	}

	if match := charMatchRegex.FindStringSubmatch(query); len(match) > 1 {
		return &match[1]
	}

	if match := withLetterMatchRegex.FindStringSubmatch(query); len(match) > 1 {
		return &match[1]
	}

	if firstVowelRegex.MatchString(query) {
		v := "a"
		return &v
	}

	if lastVowelRegex.MatchString(query) {
		v := "u"
		return &v
	}

	if vowelRegex.MatchString(query) {
		v := "a"
		return &v
	}

	return nil
}
