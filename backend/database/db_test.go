package database

import (
	"testing"
)

func TestGetEnv(t *testing.T) {
	tests := []struct {
		name         string
		key          string
		defaultValue string
		want         string
	}{
		{
			name:         "returns default when env var not set",
			key:          "NONEXISTENT_VAR",
			defaultValue: "default",
			want:         "default",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := getEnv(tt.key, tt.defaultValue)
			if got != tt.want {
				t.Errorf("getEnv() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestConfig(t *testing.T) {
	config := Config{
		Host:     "localhost",
		Port:     "5432",
		User:     "postgres",
		Password: "test",
		DBName:   "test_db",
		SSLMode:  "disable",
	}

	if config.Host != "localhost" {
		t.Errorf("Expected Host to be localhost, got %s", config.Host)
	}
	if config.Port != "5432" {
		t.Errorf("Expected Port to be 5432, got %s", config.Port)
	}
}
