package services

import (
	"time"

	"github.com/CodeEnthusiast09/string-analyzer/internal/models"
)

func (ss *StringService) CreateString(value string) (*models.StringEntry, error) {
	existing, err := ss.store.GetByValue(value)
	if err == nil && existing != nil {
		return nil, ErrDuplicateString
	}

	properties := Analyzer(value)

	entry := models.StringEntry{
		ID:         properties.SHA256Hash,
		Value:      value,
		Properties: *properties,
		CreatedAt:  time.Now(),
	}

	ss.store.Add(entry)

	return &entry, nil
}

func (ss *StringService) GetAllStrings(filter StringFilters) []models.StringEntry {
	allStrings := ss.store.GetAll()
	filtered := []models.StringEntry{}

	for _, entry := range allStrings {
		if filter.IsPalindrome != nil && entry.Properties.IsPalindrome != *filter.IsPalindrome {
			continue
		}

		if filter.MinLength != nil && entry.Properties.Length < *filter.MinLength {
			continue
		}

		if filter.MaxLength != nil && entry.Properties.Length > *filter.MaxLength {
			continue
		}

		if filter.WordCount != nil && entry.Properties.WordCount != *filter.WordCount {
			continue
		}

		if filter.ContainsCharacter != nil {
			char := *filter.ContainsCharacter
			if _, ok := entry.Properties.CharacterFrequencyMap[char]; !ok {
				continue
			}
		}
		filtered = append(filtered, entry)
	}

	return filtered
}

func (ss *StringService) GetString(value string) (*models.StringEntry, error) {
	entry, err := ss.store.GetByValue(value)
	if err != nil {
		return nil, ErrNotFound
	}

	return entry, nil
}

func (ss *StringService) DeleteString(value string) error {
	_, err := ss.store.GetByValue(value)
	if err != nil {
		return ErrNotFound
	}

	ss.store.Delete(value)

	return nil
}
