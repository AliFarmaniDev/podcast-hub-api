package validator

import (
	"strings"
	"testing"
)

// TestValidateCreateUser covers registration field and password constraints.
func TestValidateCreateUser(t *testing.T) {
	tests := []struct {
		name        string
		displayName string
		email       string
		password    string
		wantErr     bool
	}{
		{name: "valid user", displayName: "Jane Doe", email: "jane@example.com", password: "password123"},
		{name: "blank name", displayName: "  ", email: "jane@example.com", password: "password123", wantErr: true},
		{name: "long name", displayName: strings.Repeat("a", 101), email: "jane@example.com", password: "password123", wantErr: true},
		{name: "invalid email", displayName: "Jane Doe", email: "not-an-email", password: "password123", wantErr: true},
		{name: "short password", displayName: "Jane Doe", email: "jane@example.com", password: "short", wantErr: true},
		{name: "long password", displayName: "Jane Doe", email: "jane@example.com", password: strings.Repeat("a", 73), wantErr: true},
		{name: "unicode name", displayName: strings.Repeat("ی", 100), email: "jane@example.com", password: "password123"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := ValidateCreateUser(tt.displayName, tt.email, tt.password)
			if (err != nil) != tt.wantErr {
				t.Fatalf("ValidateCreateUser() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

// TestValidateLoginUser covers valid and invalid login inputs.
func TestValidateLoginUser(t *testing.T) {
	tests := []struct {
		name     string
		email    string
		password string
		wantErr  bool
	}{
		{name: "valid credentials", email: "jane@example.com", password: "password123"},
		{name: "invalid email", email: "bad-email", password: "password123", wantErr: true},
		{name: "missing password", email: "jane@example.com", password: "", wantErr: true},
		{name: "long password", email: "jane@example.com", password: strings.Repeat("a", 73), wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := ValidateLoginUser(tt.email, tt.password)
			if (err != nil) != tt.wantErr {
				t.Fatalf("ValidateLoginUser() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

// TestValidatePodcast covers podcast field validation.
func TestValidatePodcast(t *testing.T) {
	tests := []struct {
		name    string
		input   PodcastInput
		wantErr bool
	}{
		{
			name: "valid podcast",
			input: PodcastInput{
				Title:         "Go Talks",
				CoverImageURL: "https://example.com/cover.jpg",
				UserID:        1,
				CategoryID:    1,
			},
		},
		{
			name: "missing title",
			input: PodcastInput{
				UserID:     1,
				CategoryID: 1,
			},
			wantErr: true,
		},
		{
			name: "invalid cover url",
			input: PodcastInput{
				Title:         "Go Talks",
				CoverImageURL: "not-a-url",
				UserID:        1,
				CategoryID:    1,
			},
			wantErr: true,
		},
		{
			name: "missing relations",
			input: PodcastInput{
				Title: "Go Talks",
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := ValidatePodcast(tt.input)
			if (err != nil) != tt.wantErr {
				t.Fatalf("ValidatePodcast() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

// TestValidateCategory covers category name validation.
func TestValidateCategory(t *testing.T) {
	tests := []struct {
		name    string
		input   CategoryInput
		wantErr bool
	}{
		{name: "valid category", input: CategoryInput{Name: "Technology", Description: "Tech podcasts"}},
		{name: "empty name", input: CategoryInput{Description: "Tech podcasts"}, wantErr: true},
		{name: "long name", input: CategoryInput{Name: strings.Repeat("a", 101)}, wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := ValidateCategory(tt.input)
			if (err != nil) != tt.wantErr {
				t.Fatalf("ValidateCategory() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}
