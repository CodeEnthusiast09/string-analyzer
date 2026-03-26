package services

import (
	"crypto/sha256"
	"fmt"
	"strings"
	"time"
	"unicode"

	"github.com/CodeEnthusiast09/string-analyzer/internal/models"
	"github.com/CodeEnthusiast09/string-analyzer/internal/store"
)

type StringService struct {
	store *store.Store
}

func NewStringService(s *store.Store) *StringService {
	return &StringService{
		store: s,
	}
}

func (ss *StringService) Seed() {
	sampleValues := []string{
		"racecar",
		"hello world",
		" hello world",
		"A man, a plan, a canal, Panama!",
		"madam",
		"test",
		"the quick brown fox",
		"level",
		"programming",
		"noon",
		"data structures",
	}

	for _, value := range sampleValues {
		properties := Analyzer(value)

		entry := models.StringEntry{
			ID:         properties.SHA256Hash,
			Value:      value,
			Properties: *properties,
			CreatedAt:  time.Now(),
		}

		ss.store.Add(entry)
	}
}

func Analyzer(value string) *models.Properties {
	return &models.Properties{
		Length:                calculateLength(value),
		IsPalindrome:          isPalindrome(value),
		UniqueCharacters:      countUniqueCharacters(value),
		WordCount:             countWords(value),
		SHA256Hash:            generateSHA256(value),
		CharacterFrequencyMap: buildCharacterFrequencyMap(value),
	}
}

func calculateLength(value string) int {
	return len(value)
}

func countWords(value string) int {
	return len(strings.Fields(value))
}

func countUniqueCharacters(value string) int {
	seen := make(map[rune]bool)

	for _, char := range value {
		seen[char] = true
	}

	return len(seen)
}

func generateSHA256(value string) string {
	hash := sha256.Sum256([]byte(value))
	return fmt.Sprintf("%x", hash)
}

func isPalindrome(value string) bool {
	runes := []rune(strings.ToLower(value))

	cleaned := make([]rune, 0, len(runes))
	for _, char := range runes {
		if unicode.IsLetter(char) || unicode.IsNumber(char) {
			cleaned = append(cleaned, char)
		}
	}

	length := len(cleaned)
	for i := 0; i < length/2; i++ {
		if cleaned[i] != cleaned[length-1-i] {
			return false
		}
	}

	return true
}

func buildCharacterFrequencyMap(value string) map[string]int {
	frequency := make(map[string]int)

	for _, char := range value {
		frequency[string(char)]++
	}

	return frequency
}
