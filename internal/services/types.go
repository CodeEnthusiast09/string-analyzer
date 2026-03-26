package services

import (
	"fmt"
)

var (
	ErrDuplicateString = fmt.Errorf("string already exists")
	ErrNotFound        = fmt.Errorf("string does not exist")
)

type StringFilters struct {
	IsPalindrome      *bool   `json:"is_palindrome"`
	MinLength         *int    `json:"min_length"`
	MaxLength         *int    `json:"max_length"`
	WordCount         *int    `json:"word_count"`
	ContainsCharacter *string `json:"contains_character"`
}

type NLStringFilters struct {
	Original      string        `json:"original"`
	ParsedFilters StringFilters `json:"parsed_filters"`
}

type LengthConstraintResponse struct {
	MinLength *int `json:"min_length"`
	MaxLength *int `json:"max_length"`
}
