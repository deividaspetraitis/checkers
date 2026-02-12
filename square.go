package checkers

import "fmt"

// NewSquare constructs a new square with given [row,column] coordinates.
func NewSquare(row, column int) Square {
	return Square{
		Row:    row,
		Column: column,
	}
}

// Square represents a square coordinates on the board
type Square struct {
	Row, Column int
}

// String returns string representation of Square
func (s Square) String() string {
	return fmt.Sprintf("%d.%d", s.Row, s.Column)
}
