package cmd

import (
	"strings"
	"testing"
)

func TestGenerateRandomString(t *testing.T) {
	tests := []struct {
		name        string
		length      int
		charset     string
		expectError bool
	}{
		{
			name:        "Valid length and charset",
			length:      32,
			charset:     defaultCharset,
			expectError: false,
		},
		{
			name:        "Custom charset",
			length:      10,
			charset:     "!@#$%",
			expectError: false,
		},
		{
			name:        "Zero length",
			length:      0,
			charset:     defaultCharset,
			expectError: true,
		},
		{
			name:        "Negative length",
			length:      -5,
			charset:     defaultCharset,
			expectError: true,
		},
		{
			name:        "Empty charset",
			length:      16,
			charset:     "",
			expectError: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := generateRandomString(tt.length, tt.charset)

			if tt.expectError {
				if err == nil {
					t.Errorf("Expected an error but got none")
				}
				return
			}

			if err != nil {
				t.Errorf("Unexpected error: %v", err)
				return
			}

			if len(result) != tt.length {
				t.Errorf("Expected length %d, got %d", tt.length, len(result))
			}

			for _, char := range result {
				if !strings.ContainsRune(tt.charset, char) {
					t.Errorf("Generated string contains invalid character '%c'", char)
				}
			}
		})
	}
}

func TestGenerateRandomStringUniqueness(t *testing.T) {
	// Generate two strings and ensure they are different
	str1, err := generateRandomString(32, defaultCharset)
	if err != nil {
		t.Fatalf("Failed to generate first string: %v", err)
	}

	str2, err := generateRandomString(32, defaultCharset)
	if err != nil {
		t.Fatalf("Failed to generate second string: %v", err)
	}

	if str1 == str2 {
		t.Errorf("Generated strings are not unique: %s == %s", str1, str2)
	}
}
