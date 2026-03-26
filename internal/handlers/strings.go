package handlers

import (
	"errors"
	"log"
	"net/http"

	"github.com/CodeEnthusiast09/string-analyzer/internal/models"
	"github.com/CodeEnthusiast09/string-analyzer/internal/services"
	"github.com/gin-gonic/gin"
)

type StringHandler struct {
	service *services.StringService
}

type ResponseHelper struct {
	Data           []models.StringEntry `json:"data"`
	Count          int                  `json:"count"`
	FiltersApplied map[string]any       `json:"filters_applied"`
}

func NewStringHandler(s *services.StringService) *StringHandler {
	return &StringHandler{
		service: s,
	}
}

func (sh *StringHandler) CreateString(c *gin.Context) {
	var body CreateStringRequest
	if err := c.ShouldBindJSON(&body); err != nil {
		c.JSON(400, gin.H{"error": err.Error()})
		return
	}

	entry, err := sh.service.CreateString(body.Value)
	if err != nil {
		if errors.Is(err, services.ErrDuplicateString) {
			log.Printf("String already exists: %v", err)
			c.JSON(http.StatusConflict, gin.H{"error": "String already exists"})
			return
		}

		log.Printf("Unexpected error creating string: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Internal server error"})
		return
	}
	c.JSON(http.StatusCreated, entry)
}

func (sh *StringHandler) GetAllStrings(c *gin.Context) {
	var query GetAllStringsQuery
	if err := c.ShouldBindQuery(&query); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	filter := services.StringFilters{
		IsPalindrome:      query.IsPalindrome,
		MinLength:         query.MinLength,
		MaxLength:         query.MaxLength,
		WordCount:         query.WordCount,
		ContainsCharacter: query.ContainsCharacter,
	}

	entries := sh.service.GetAllStrings(filter)

	filtersApplied := make(map[string]any)

	if filter.IsPalindrome != nil {
		filtersApplied["is_palindrome"] = *filter.IsPalindrome
	}

	if filter.MinLength != nil {
		filtersApplied["min_length"] = *filter.MinLength
	}

	if filter.MaxLength != nil {
		filtersApplied["max_length"] = *filter.MaxLength
	}

	if filter.WordCount != nil {
		filtersApplied["word_count"] = *filter.WordCount
	}

	if filter.ContainsCharacter != nil {
		filtersApplied["contains_character"] = *filter.ContainsCharacter
	}

	response := ResponseHelper{
		Data:           entries,
		Count:          len(entries),
		FiltersApplied: filtersApplied,
	}

	c.JSON(http.StatusOK, response)
}

func (sh *StringHandler) GetString(c *gin.Context) {
	value := c.Param("value")

	entry, err := sh.service.GetString(value)
	if err != nil {
		if errors.Is(err, services.ErrNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"error": "String not found"})
			return
		}

		log.Printf("Unexpected error retrieving string: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Internal server error"})
		return
	}

	c.JSON(http.StatusOK, entry)
}

func (sh *StringHandler) DeleteString(c *gin.Context) {
	value := c.Param("value")

	err := sh.service.DeleteString(value)
	if err != nil {
		if errors.Is(err, services.ErrNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"error": "String not found"})
			return
		}

		log.Printf("Unexpected error deleting string: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Internal server error"})
		return
	}

	c.Status(http.StatusNoContent)
}

func (sh *StringHandler) GetStringsByNaturalLanguage(c *gin.Context) {
	query := c.Query("query")
	if query == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Query parameter is required"})
		return
	}

	nlFilters, err := services.ParseNaturalLanguage(query)
	if err != nil {
		log.Printf("Failed to parse natural language: %v", err)
		c.JSON(http.StatusBadRequest, gin.H{"error": "Failed to parse query"})
		return
	}

	entries := sh.service.GetAllStrings(nlFilters.ParsedFilters)

	parsedFilters := make(map[string]any)

	if nlFilters.ParsedFilters.IsPalindrome != nil {
		parsedFilters["is_palindrome"] = *nlFilters.ParsedFilters.IsPalindrome
	}

	if nlFilters.ParsedFilters.MinLength != nil {
		parsedFilters["min_length"] = *nlFilters.ParsedFilters.MinLength
	}

	if nlFilters.ParsedFilters.MaxLength != nil {
		parsedFilters["max_length"] = *nlFilters.ParsedFilters.MaxLength
	}

	if nlFilters.ParsedFilters.WordCount != nil {
		parsedFilters["word_count"] = *nlFilters.ParsedFilters.WordCount
	}

	if nlFilters.ParsedFilters.ContainsCharacter != nil {
		parsedFilters["contains_character"] = *nlFilters.ParsedFilters.ContainsCharacter
	}

	response := gin.H{
		"data":  entries,
		"count": len(entries),
		"interpreted_query": gin.H{
			"original":       nlFilters.Original,
			"parsed_filters": parsedFilters,
		},
	}

	c.JSON(http.StatusOK, response)
}
