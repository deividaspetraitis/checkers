package checkers

import "testing"

func TestNewSquare(t *testing.T) {
	tests := []struct {
		name   string
		square Square
		row    int
		column int
	}{
		{
			name:   "Valid square with row 3 and column 5",
			square: NewSquare(3, 5),
			row:    3,
			column: 5,
		},
		{
			name:   "Valid square with row 0 and column 0",
			square: NewSquare(0, 0),
			row:    0,
			column: 0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.square.Row != tt.row {
				t.Fatalf("expected row to be %d, but got %d", tt.row, tt.square.Row)
			}

			if tt.square.Column != tt.column {
				t.Fatalf("expected column to be %d, but got %d", tt.column, tt.square.Column)
			}
		})
	}
}

func TestSquare_String(t *testing.T) {
	tests := []struct {
		name     string
		square   Square
		expected string
	}{
		{
			name:     "Valid square with row 3 and column 5",
			square:   NewSquare(3, 5),
			expected: "3.5",
		},
		{
			name:     "Valid square with row 0 and column 0",
			square:   NewSquare(0, 0),
			expected: "0.0",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.square.String(); got != tt.expected {
				t.Fatalf("expected string representation to be %s, but got %s", tt.expected, got)
			}
		})
	}
}
