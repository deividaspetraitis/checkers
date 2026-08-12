package checkers

import (
	"testing"

	"github.com/google/go-cmp/cmp"
)

func TestPlayerOpponent(t *testing.T) {
	tests := []struct {
		name     string
		player   Player
		expected Player
	}{
		{
			name:     "RedPlayer should return BlackPlayer",
			player:   RedPlayer,
			expected: BlackPlayer,
		},
		{
			name:     "BlackPlayer should return RedPlayer",
			player:   BlackPlayer,
			expected: RedPlayer,
		},
		{
			name:     "UnknownPlayer should return UnknownPlayer",
			player:   UnknownPlayer,
			expected: UnknownPlayer,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := tt.player.Opponent()
			if diff := cmp.Diff(result, tt.expected); diff != "" {
				t.Errorf("Opponent() mismatch (-want +got):\n%s", diff)
			}
		})
	}
}

func TestPlayerString(t *testing.T) {
	tests := []struct {
		name     string
		player   Player
		expected string
	}{
		{
			name:     "RedPlayer should return 'R'",
			player:   RedPlayer,
			expected: "R",
		},
		{
			name:     "BlackPlayer should return 'B'",
			player:   BlackPlayer,
			expected: "B",
		},
		{
			name:     "UnknownPlayer should return 'U'",
			player:   UnknownPlayer,
			expected: "U",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := tt.player.String()
			if diff := cmp.Diff(result, tt.expected); diff != "" {
				t.Errorf("String() mismatch (-want +got):\n%s", diff)
			}
		})
	}
}
