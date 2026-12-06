package server

import "testing"

// TestResolveAuthConfig checks allowed modes and invalid auth configuration.
func TestResolveAuthConfig(t *testing.T) {
	tests := []struct {
		name        string
		appEnv      string
		publicReads string
		jwtSecret   string
		wantJWT     bool
		wantPublic  bool
		wantErr     bool
	}{
		{
			name:      "production requires a secret",
			appEnv:    "production",
			jwtSecret: "01234567890123456789012345678901",
			wantJWT:   true,
		},
		{
			name:        "development can expose reads without a secret",
			appEnv:      "development",
			publicReads: "true",
			wantPublic:  true,
		},
		{
			name:        "production cannot expose reads",
			appEnv:      "production",
			publicReads: "true",
			wantErr:     true,
		},
		{
			name:        "short secret is rejected",
			appEnv:      "development",
			publicReads: "true",
			jwtSecret:   "short",
			wantErr:     true,
		},
		{
			name:        "invalid public read setting is rejected",
			appEnv:      "development",
			publicReads: "sometimes",
			jwtSecret:   "01234567890123456789012345678901",
			wantErr:     true,
		},
		{
			name:    "missing secret without public reads is rejected",
			appEnv:  "development",
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			config, err := resolveAuthConfig(tt.appEnv, tt.publicReads, tt.jwtSecret)
			if (err != nil) != tt.wantErr {
				t.Fatalf("resolveAuthConfig() error = %v, wantErr %v", err, tt.wantErr)
			}
			if tt.wantErr {
				return
			}
			if config.jwtEnabled != tt.wantJWT || config.publicReads != tt.wantPublic {
				t.Fatalf("resolveAuthConfig() = %+v", config)
			}
		})
	}
}
