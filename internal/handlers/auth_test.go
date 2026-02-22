package handlers

import (
	"testing"
)

func TestValidatePassword(t *testing.T) {
	tests := []struct {
		name     string
		password string
		expected string
	}{
		{
			name:     "Valid Password",
			password: "StrongPassword123!",
			expected: "",
		},
		{
			name:     "Too Short",
			password: "Short1!",
			expected: "Password must be at least 8 characters long.",
		},
		{
			name:     "No Uppercase",
			password: "weakpassword123!",
			expected: "Password must contain at least one uppercase letter.",
		},
		{
			name:     "No Lowercase",
			password: "WEAKPASSWORD123!",
			expected: "Password must contain at least one lowercase letter.",
		},
		{
			name:     "No Number",
			password: "WeakPassword!",
			expected: "Password must contain at least one number.",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := validatePassword(tt.password)
			if result != tt.expected {
				t.Errorf("expected %q, got %q", tt.expected, result)
			}
		})
	}
}
