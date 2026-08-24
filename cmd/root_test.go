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

func TestGenerateRandomStringDistribution(t *testing.T) {
	// rejection sampling이 편향을 만들지 않는지 카이제곱 검정으로 확인한다.
	cs := "ab"
	const n = 20000
	result, err := generateRandomString(n, cs)
	if err != nil {
		t.Fatalf("Failed to generate: %v", err)
	}

	countA := strings.Count(result, "a")
	countB := n - countA
	expected := float64(n) / 2
	chi := float64(countA-countB) * float64(countA-countB) / expected

	// 자유도 1, 유의수준 0.001의 임계값 10.83
	if chi > 10.83 {
		t.Errorf("Distribution is biased: a=%d b=%d chi=%.2f", countA, countB, chi)
	}
}

func TestGenerateRandomStringSingleChar(t *testing.T) {
	result, err := generateRandomString(8, "x")
	if err != nil {
		t.Fatalf("Failed to generate: %v", err)
	}
	if result != "xxxxxxxx" {
		t.Errorf("Expected all 'x', got %q", result)
	}
}
