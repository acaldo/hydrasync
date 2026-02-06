package handlers

import (
	"testing"
	"time"
)

func TestFormatDuration(t *testing.T) {
	tests := []struct {
		name     string
		duration time.Duration
		expected string
	}{
		{
			name:     "millisecond range",
			duration: 123 * time.Millisecond,
			expected: "123ms",
		},
		{
			name:     "second range",
			duration: 2500 * time.Millisecond,
			expected: "3s", // Round to Second
		},
		{
			name:     "exactly one second",
			duration: 1 * time.Second,
			expected: "1s",
		},
		{
			name:     "millisecond rounding",
			duration: 123400 * time.Microsecond,
			expected: "123ms",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := formatDuration(tt.duration)
			if result != tt.expected {
				t.Errorf("formatDuration(%v) = %v; want %v", tt.duration, result, tt.expected)
			}
		})
	}
}
