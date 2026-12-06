package server

import (
	"errors"
	"strings"
)

type authConfig struct {
	jwtEnabled  bool
	publicReads bool
}

func resolveAuthConfig(appEnv, publicReadsValue, jwtSecret string) (authConfig, error) {
	isDevelopment := strings.EqualFold(strings.TrimSpace(appEnv), "development")
	var publicReads bool
	switch strings.ToLower(strings.TrimSpace(publicReadsValue)) {
	case "", "false":
	case "true":
		if !isDevelopment {
			return authConfig{}, errors.New("DEV_PUBLIC_READS is only allowed in development")
		}
		publicReads = true
	default:
		return authConfig{}, errors.New("DEV_PUBLIC_READS must be true or false")
	}

	secretLength := len(strings.TrimSpace(jwtSecret))
	if secretLength == 0 && isDevelopment && publicReads {
		return authConfig{publicReads: true}, nil
	}
	if secretLength < 32 {
		return authConfig{}, errors.New("JWT_SECRET must be at least 32 characters")
	}

	return authConfig{jwtEnabled: true, publicReads: publicReads}, nil
}
