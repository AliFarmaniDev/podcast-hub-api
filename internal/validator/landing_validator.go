package validator

import (
	"errors"

	playgroundValidator "github.com/go-playground/validator/v10"
)

// landingFieldsValidator validates banner and guest request fields.
var landingFieldsValidator = playgroundValidator.New()

// BannerInput contains fields accepted when updating the landing banner.
type BannerInput struct {
	Title    string `json:"title" validate:"required,max=200"`
	Subtitle string `json:"subtitle" validate:"max=2000"`
	ImageURL string `json:"image_url" validate:"required,url,max=2048"`
	LinkURL  string `json:"link_url" validate:"omitempty,url,max=2048"`
}

// GuestInput contains fields accepted when creating or updating a guest.
type GuestInput struct {
	Name     string `json:"name" validate:"required,max=100"`
	Bio      string `json:"bio" validate:"max=5000"`
	ImageURL string `json:"image_url" validate:"omitempty,url,max=2048"`
}

// ValidateBanner checks required banner content and URL fields.
func ValidateBanner(input BannerInput) error {
	if err := landingFieldsValidator.Struct(input); err != nil {
		return errors.New("title, image_url, and optional link_url must be valid; text fields must be within their length limits")
	}
	return nil
}

// ValidateGuest checks the guest name and optional profile fields.
func ValidateGuest(input GuestInput) error {
	if err := landingFieldsValidator.Struct(input); err != nil {
		return errors.New("name is required; guest fields must be within their length limits and URLs must be valid")
	}
	return nil
}
