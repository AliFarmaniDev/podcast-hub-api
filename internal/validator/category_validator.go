package validator

import (
	"errors"

	playgroundValidator "github.com/go-playground/validator/v10"
)

// categoryFieldsValidator validates category request fields.
var categoryFieldsValidator = playgroundValidator.New()

// CategoryInput contains fields accepted when creating or updating a category.
type CategoryInput struct {
	Name        string `json:"name" validate:"required,max=100"`
	Description string `json:"description"`
}

// ValidateCategory checks the category name and returns a client-safe error.
func ValidateCategory(input CategoryInput) error {
	if err := categoryFieldsValidator.Struct(input); err != nil {
		var validationErrors playgroundValidator.ValidationErrors
		if !errors.As(err, &validationErrors) || len(validationErrors) == 0 {
			return errors.New("invalid category data")
		}
		return errors.New("name is required and must be at most 100 characters")
	}
	return nil
}
