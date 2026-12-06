package validator

import (
	"errors"

	playgroundValidator "github.com/go-playground/validator/v10"
)

// podcastFieldsValidator validates podcast request fields.
var podcastFieldsValidator = playgroundValidator.New()

// PodcastInput contains fields accepted when creating or updating a podcast.
type PodcastInput struct {
	Title         string `json:"title" validate:"required,max=200"`
	Description   string `json:"description"`
	CoverImageURL string `json:"cover_image_url" validate:"omitempty,url,max=2048"`
	UserID        uint   `json:"user_id" validate:"required,gt=0"`
	CategoryID    uint   `json:"category_id" validate:"required,gt=0"`
	GuestIDs      []uint `json:"guest_ids" validate:"dive,gt=0"`
}

// ValidatePodcast checks podcast fields and formats validation errors.
func ValidatePodcast(input PodcastInput) error {
	if err := podcastFieldsValidator.Struct(input); err != nil {
		var validationErrors playgroundValidator.ValidationErrors
		if !errors.As(err, &validationErrors) || len(validationErrors) == 0 {
			return errors.New("invalid podcast data")
		}

		field := validationErrors[0]
		switch field.StructField() {
		case "Title":
			return errors.New("title is required and must be at most 200 characters")
		case "CoverImageURL":
			return errors.New("cover_image_url must be a valid URL of at most 2048 characters")
		case "UserID":
			return errors.New("user_id must be greater than zero")
		case "CategoryID":
			return errors.New("category_id must be greater than zero")
		}
		return errors.New("invalid podcast data")
	}
	return nil
}
