package handlers

type CreateStringRequest struct {
	Value string `json:"value" binding:"required"`
}

type GetAllStringsQuery struct {
	IsPalindrome      *bool   `form:"is_palindrome"`
	MinLength         *int    `form:"min_length"`
	MaxLength         *int    `form:"max_length"`
	WordCount         *int    `form:"word_count"`
	ContainsCharacter *string `form:"contains_character"`
}
