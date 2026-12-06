package pagination

import (
	"errors"
	"strconv"
	"strings"
	"unicode/utf8"
)

// Pagination limits protect list endpoints from oversized queries.
const (
	DefaultLimit = 20
	MaxLimit     = 100
	MaxQuerySize = 100
)

// Params contains parsed list filters and calculated offset values.
type Params struct {
	Page   int
	Limit  int
	Offset int
	Query  string
}

// Metadata describes the current page and matching record count.
type Metadata struct {
	Page       int   `json:"page"`
	Limit      int   `json:"limit"`
	Total      int64 `json:"total"`
	TotalPages int64 `json:"total_pages"`
}

// Parse validates list query values and applies safe defaults.
func Parse(pageValue, limitValue, query string) (Params, error) {
	page, err := parsePositiveInt(pageValue, 1)
	if err != nil {
		return Params{}, errors.New("page must be a positive integer")
	}

	limit, err := parsePositiveInt(limitValue, DefaultLimit)
	if err != nil || limit > MaxLimit {
		return Params{}, errors.New("limit must be between 1 and 100")
	}

	query = strings.TrimSpace(query)
	if utf8.RuneCountInString(query) > MaxQuerySize {
		return Params{}, errors.New("q must be at most 100 characters")
	}

	maxInt := int(^uint(0) >> 1)
	if page-1 > maxInt/limit {
		return Params{}, errors.New("page is too large")
	}

	return Params{
		Page:   page,
		Limit:  limit,
		Offset: (page - 1) * limit,
		Query:  query,
	}, nil
}

// NewMetadata calculates page counts for a result set.
func NewMetadata(params Params, total int64) Metadata {
	totalPages := total / int64(params.Limit)
	if total%int64(params.Limit) != 0 {
		totalPages++
	}

	return Metadata{
		Page:       params.Page,
		Limit:      params.Limit,
		Total:      total,
		TotalPages: totalPages,
	}
}

// parsePositiveInt returns a positive query value or its default.
func parsePositiveInt(value string, fallback int) (int, error) {
	if value == "" {
		return fallback, nil
	}

	parsed, err := strconv.Atoi(value)
	if err != nil || parsed < 1 {
		return 0, errors.New("value must be positive")
	}
	return parsed, nil
}
