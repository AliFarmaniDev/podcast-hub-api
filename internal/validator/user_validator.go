package validator

import (
	"errors"
	"strings"

	playgroundValidator "github.com/go-playground/validator/v10"
)

// userFieldsValidator validates registration and login fields.
var userFieldsValidator = playgroundValidator.New()

// createUserFields defines validation rules for new accounts.
type createUserFields struct {
	Name     string `validate:"required,max=100"`
	Email    string `validate:"required,email,max=255"`
	Password string `validate:"required"`
}

// loginUserFields defines validation rules for login credentials.
type loginUserFields struct {
	Email    string `validate:"required,email,max=255"`
	Password string `validate:"required"`
}

// ValidateCreateUser validates registration fields and password length.
func ValidateCreateUser(name, email, password string) error {
	fields := createUserFields{
		Name:     strings.TrimSpace(name),
		Email:    strings.TrimSpace(email),
		Password: password,
	}
	if err := userFieldsValidator.Struct(fields); err != nil {
		return validationMessage(err)
	}
	if strings.TrimSpace(password) == "" || len(password) < 8 || len(password) > 72 {
		return errors.New("password must be between 8 and 72 bytes")
	}
	return nil
}

// ValidateLoginUser validates login credentials and password length.
func ValidateLoginUser(email, password string) error {
	fields := loginUserFields{
		Email:    strings.TrimSpace(email),
		Password: password,
	}
	if err := userFieldsValidator.Struct(fields); err != nil {
		return validationMessage(err)
	}
	if strings.TrimSpace(password) == "" || len(password) > 72 {
		return errors.New("password is required and must be at most 72 bytes")
	}
	return nil
}

// validationMessage converts validator details into safe client-facing text.
func validationMessage(err error) error {
	var validationErrors playgroundValidator.ValidationErrors
	if !errors.As(err, &validationErrors) || len(validationErrors) == 0 {
		return errors.New("invalid user data")
	}

	field := validationErrors[0]
	switch field.StructField() {
	case "Name":
		return errors.New("name is required and must be at most 100 characters")
	case "Email":
		if field.Tag() == "email" {
			return errors.New("a valid email is required")
		}
		return errors.New("email is required and must be at most 255 characters")
	case "Password":
		return errors.New("password is required")
	}
	return errors.New("invalid user data")
}
