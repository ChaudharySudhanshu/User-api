package service

import (
	"testing"
	"time"
)

func TestCalculateAge(t *testing.T) {
	tests := []struct {
		name     string
		dob      time.Time
		now      time.Time
		expected int
	}{
		{
			name:     "birthday not yet reached this year",
			dob:      time.Date(1990, 5, 10, 0, 0, 0, 0, time.UTC),
			now:      time.Date(2025, 5, 9, 0, 0, 0, 0, time.UTC),
			expected: 34,
		},
		{
			name:     "birthday is today",
			dob:      time.Date(1990, 5, 10, 0, 0, 0, 0, time.UTC),
			now:      time.Date(2025, 5, 10, 0, 0, 0, 0, time.UTC),
			expected: 35,
		},
		{
			name:     "birthday already passed this year",
			dob:      time.Date(1990, 5, 10, 0, 0, 0, 0, time.UTC),
			now:      time.Date(2025, 6, 13, 0, 0, 0, 0, time.UTC),
			expected: 35,
		},
		{
			name:     "born this year before today",
			dob:      time.Date(2025, 1, 1, 0, 0, 0, 0, time.UTC),
			now:      time.Date(2025, 6, 13, 0, 0, 0, 0, time.UTC),
			expected: 0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := CalculateAge(tt.dob, tt.now)
			if got != tt.expected {
				t.Fatalf("CalculateAge() = %d, want %d", got, tt.expected)
			}
		})
	}
}
