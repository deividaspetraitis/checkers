package checkers

import (
	"context"
	"fmt"
	"strings"

	"github.com/deividaspetraitis/checkers/errors"
)

const (
	SIZE   = 8  //  board area of size*size
	PIECES = 12 // total playable pieces on the board
)

// NewBoard returns a newly created an initialized with starting positions game board.
func NewBoard() Board {
	board := *new(Board)

	// Initialisation of the board with starting positions
	// places each players Pieces on the board, for example:
	//
	//   |---|---|---|---|---|---|---|---|
	// 0 |   | R |   | W |   | W |   | W |
	//   |---|---|---|---|---|---|---|---|
	// 1 | W |   | W |   | W |   | W |   |
	//   |---|---|---|---|---|---|---|---|
	// 2 |   | W |   | W |   | W |   | W |
	//   |---|---|---|---|---|---|---|---|
	// 3 |   |   |   |   |   |   |   |   |
	//   |---|---|---|---|---|---|---|---|
	// 4 |   |   |   |   |   |   |   |   |
	//   |---|---|---|---|---|---|---|---|
	// 5 | B |   | B |   | B |   | B |   |
	//   |---|---|---|---|---|---|---|---|
	// 6 |   | B |   | B |   | B |   | B |
	//   |---|---|---|---|---|---|---|---|
	// 7 | B |   | B |   | B |   | B |   |
	//   |---|---|---|---|---|---|---|---|
	//     0   1   2   3   4   5   6   7
	//
	// Initialization is done by iterating over a new and initially empty board
	// in a column by column fashion thus, placing Pieces for all rows for 1st column,
	// then move to the second column and so on.
	//
	// Red pieces are placed on every playable square in rows 0–2.
	// Black pieces are placed on every playable square in rows 5–7.
	//
	// For example:
	//
	//  [row, column]
	//
	//  [0, 0] - not playable
	//  [0, 1] - Red Player
	//  [0, 2] - not playable
	//  ...
	//  [5, 0] - Black Player
	//  [5, 1] - not playable
	//  [5, 2] - Black Player
	board.ForEach(func(s Square, _ *Piece) bool {
		// Skip non-playable squares early
		if !board.IsSquarePlayable(s) {
			return true // continue to next square
		}

		if s.Row <= 2 {
			var ok bool
			board, ok = board.set(s, NewPiece(RedPlayer, NotKing))
			if !ok {
				panic(fmt.Sprintf("Unable to initialize board with piece at square %v for Red Player", s))
			}
		}

		if s.Row >= 5 {
			var ok bool
			board, ok = board.set(s, NewPiece(BlackPlayer, NotKing))
			if !ok {
				panic(fmt.Sprintf("Unable to initialize board with piece at square %v for Black Player", s))
			}
		}

		return true
	})

	return board
}

/*
Board represents 8x8 grid composed of squares alternating between light and dark colors starting from top left where only dark squares are used for placing pieces and making moves.
Initially board is initialized with 12 pieces placed for each player on the dark squares on the rows closest to the top/bottom edges of the board.
To refer to squares on the board [row, column] coordinates representation is used, where [0,0] defines the top-left corner of the board as a starting edge of a board.

Boards main responsibility is answering following questions:
  - What is the layout of the board, - how many rows, columns there are?
  - What squares are playable?
  - How to address each square?
  - What Piece belongs to what square?

An example board with starting positions can be visualised as:

	  |---|---|---|---|---|---|---|---|
	0 |   | W |   | W |   | W |   | W |
	  |---|---|---|---|---|---|---|---|
	1 | W |   | W |   | W |   | W |   |
	  |---|---|---|---|---|---|---|---|
	2 |   | W |   | W |   | W |   | W |
	  |---|---|---|---|---|---|---|---|
	3 |   |   |   |   |   |   |   |   |
	  |---|---|---|---|---|---|---|---|
	4 |   |   |   |   |   |   |   |   |
	  |---|---|---|---|---|---|---|---|
	5 | B |   | B |   | B |   | B |   |
	  |---|---|---|---|---|---|---|---|
	6 |   | B |   | B |   | B |   | B |
	  |---|---|---|---|---|---|---|---|
	7 | B |   | B |   | B |   | B |   |
	  |---|---|---|---|---|---|---|---|
	    0   1   2   3   4   5   6   7

	where `W` represents White Player pieces and `B` represents Black Player pieces.

The above board after initialization first two rows starting with [0,0] the board would have following layout:

	The structure of the board is in the form of [row, column]
	[0][0] = not_playable
	[0][1] = w
	[0][2] = not_playable
	[0][3] = w
	[0][4] = not_playable
	[0][5] = w
	[0][6] = not_playable
	[0][7] = w

	[1][0] = w
	[1][1] = not_playable
	[1][2] = w
	[1][3] = not_playable
	[1][4] = w
	[1][5] = not_playable
	[1][6] = w
	[1][7] = not_playable
*/
type Board [SIZE][SIZE]*Piece

// set updates a board by placing given Piece on the board given
// given coordinates [row, column] and returning whether the operation
// was successful or not.
// No mutations are mode to existing board instead a new copy with reflected changes returned.
// Failure to update a board will lead returning existing board indicating a failure.
// Method ignores whether the square is empty before placing a piece.
//
// Note: This method is normally not indented for any other scenarios than board
// initialization or tests for all other cases you want to use Move!
func (b Board) set(s Square, p *Piece) (Board, bool) {
	if !b.IsSquarePlayable(s) {
		return b, false
	}

	// Copy the board
	copy := b

	// Assign a Piece
	copy[s.Row][s.Column] = p

	return copy, true
}

// Get returns a Piece located at square.
// If the square is NOT playable or does not contains a piece
// a nil.
func (b Board) Get(ctx context.Context, s Square) *Piece {
	if !b.IsSquarePlayable(s) {
		return nil
	}

	return b[s.Row][s.Column]
}

// SimpleMove applies a simple move on the board.
// Method is also responsible for promoting a piece to a king
// type according to the game rules.
// No mutations are mode to existing board
// instead a new copy with reflected changes is returned.
// Note that board does not know the rules of a game and will
// apply a move if one is available. It is a responsibility for
// Board client to enforce higher level game rules.
func (b Board) SimpleMove(ctx context.Context, move Move) (Board, error) {
	if move.IsEmpty() {
		return b, errors.Newf("move path [ %s ] is empty", move)
	}

	// starting square is the first element of the move path
	square := move[0]
	dest := move[1]

	// retrieve available simple moves
	moves := squareSimpleMoves(ctx, b, square)
	if moves.IsEmpty() {
		return b, errors.Newf("no simple moves available for Piece at square [ %s ]", square)
	}

	// Simple moves must contain given move path
	if !moves.Contains(move) {
		return b, errors.Newf("move path [ %s ] is not valid simple move", move)
	}

	// Copy the board
	cp := b

	// retrieve piece
	piece := cp.Get(ctx, square)
	if piece == nil {
		return b, errors.Newf("board does not contain a piece for square [ %s ]", square)
	}

	// promote to a king when destination square
	// lands on last the row on the opposite side of a board
	if promoteToKing(piece, dest) {
		piece = NewPiece(piece.Player, IsKing)
	}

	// swap piece from source to destination square
	cp[square.Row][square.Column], cp[dest.Row][dest.Column] = nil, piece

	return cp, nil
}

// CaptureMove applies a capture move on the board.
// Method is also responsible for promoting a piece to a king
// type according to the game rules.
// No mutations are mode to existing board
// instead a new copy with reflected changes is returned.
// Note that board does not know the rules of a game and will
// apply a move if one is available. It is a responsibility for
// Board client to enforce higher level game rules.
func (b Board) CaptureMove(ctx context.Context, move Move) (Board, error) {
	if move.IsEmpty() {
		return b, errors.Newf("move path [ %s ] is empty", move)
	}

	square := move[0] // starting square is the first element of the move path
	dest := move[1]   // destination square is the second element of the move path

	// retrieve available capture moves
	moves := squareCaptureMoves(ctx, b, square)
	if moves.IsEmpty() {
		return b, errors.Newf("no capture moves available for piece at square [ %s ]", square)
	}

	// capture moves must contain given move path
	if !moves.Contains(move) {
		return b, errors.Newf("move path [ %s ] is not valid capture move", move)
	}

	// retrieve capture target square
	capturedSquare, ok := capturedSquare(move)
	if !ok {
		return b, errors.Newf("unable to determine captured square for move path [ %s ]", move)
	}

	// Copy the board
	cp := b

	// retrieve piece
	piece := cp.Get(ctx, square)
	if piece == nil {
		return b, errors.Newf("board does not contain a piece for square [ %s ]", square)
	}

	// promote to a king when destination square
	// lands on last the row on the opposite side of a board
	if promoteToKing(piece, dest) {
		piece = NewPiece(piece.Player, IsKing)
	}

	// swap piece from source to destination square
	cp[square.Row][square.Column], cp[dest.Row][dest.Column] = nil, piece

	// remove captured piece
	cp[capturedSquare.Row][capturedSquare.Column] = nil

	return cp, nil
}

// IsSquarePlayable determines whether the square is playable or not.
// Square is represented in a form of [row, column] coordinates.
// Based on the visual board example documented under Board data type and a rule that
// the board always starting with a white square we can construct a following table listing playable squares on the board:
//
//	Row : Column
//	0  : 1, 3, 5, 7
//	1  : 0, 2, 4, 6
//	2  : 1, 3, 5, 7
//	3  : 0, 2, 4, 6
//	4  : 1, 3, 5, 7
//	5  : 0, 2, 4, 6
//	6  : 1, 3, 5, 7
//	7  : 0, 2, 4, 6
//
// Table above indicates that a square in a form [row, column] located at [0, 1] is playable while [0, 0] is not.
//
// Additionally any square that is not within the bounds of the board is
func (b Board) IsSquarePlayable(s Square) bool {
	// Early out of bounds range check
	if s.Row < 0 || s.Row >= SIZE || s.Column < 0 || s.Column >= SIZE {
		return false // Out of bounds
	}

	// By analysing listed table further the following conclusions are derived defining a playable square.
	//
	// - Squares are playable for even row  all non-even columns ( ( row % 2) == 0 AND (column % 2) != 0 )
	// - Squares are playable for non-even row all even columns ( ( row % 2 ) != 0 AND ( column % 2 ) == 0 )
	// Note: this can be simplified further
	return ((s.Row%2) == 0 && (s.Column%2) != 0) || ((s.Row%2) != 0 && (s.Column%2) == 0)
}

// ForEach iterates over the board yielding square and it's piece
func (b Board) ForEach(yield func(Square, *Piece) bool) {
	for row := range SIZE {
		for column := range SIZE {
			s := NewSquare(row, column)
			p := b[row][column]
			if !yield(s, p) {
				return
			}
		}
	}
}

// String returns a string representation of the board useful for debugging and testing purposes
// Function implemented with AI.
func (b Board) String() string {
	const n = SIZE

	// Builds: "   |---|---|...|---|\n"
	border := "   |"
	for i := 0; i < n; i++ {
		border += "---|"
	}
	border += "\n"

	var sb strings.Builder

	// Top border
	sb.WriteString(border)

	for row := 0; row < n; row++ {
		// Row label
		sb.WriteString(fmt.Sprintf("%2d |", row))

		for col := 0; col < n; col++ {
			sq := NewSquare(row, col)

			// Default: empty cell
			cell := "   "

			// If you want non-playable squares to also be blank (as in your ASCII),
			// just keep them as "   ".
			// If playable and has a piece, show it.
			if b.IsSquarePlayable(sq) {
				if p := b.Get(context.TODO(), sq); p != nil {
					cell = fmt.Sprintf(" %s ", p) // assumes p.String() is "W"/"B"/"!"
				}
			}

			sb.WriteString(cell)
			sb.WriteString("|")
		}

		sb.WriteString("\n")
		sb.WriteString(border)
	}

	// Bottom column indices: "     0   1   2 ...\n"
	sb.WriteString("    ")
	for col := 0; col < n; col++ {
		sb.WriteString(fmt.Sprintf(" %d  ", col))
	}
	sb.WriteString("\n")

	return sb.String()
}

// GetPiecesCount returns the number of pieces currently on the board.
func (b Board) GetPiecesCount() int {
	var num int
	b.ForEach(func(s Square, p *Piece) bool {
		if p != nil {
			num++
		}
		return true
	})

	return num
}

// boardPlayerSquares collects and returns all squares occupied by player p.
// implementation simply iterates over all the
// player pieces on the board and computes simple moves for each piece.
func (b Board) playerSquares(_ context.Context, p Player) Squares {
	// implementation simply iterates over all the
	// player pieces on the board and computes simple moves for each piece.
	var squares []Square // player squares
	b.ForEach(func(s Square, piece *Piece) bool {
		if piece != nil && piece.Player == p {
			squares = append(squares, s)
		}
		return true
	})

	return squares
}
