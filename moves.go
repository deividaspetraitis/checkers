package checkers

import (
	"context"
	"slices"
)

// moveRowDeltas describes available row movements
// for each player and piece type.
var moveRowDeltas = [2][2][]int{
	RedPlayer: {
		{+1},     // non king piece moves forward only
		{+1, -1}, // king piece can move both forward and backward
	},
	BlackPlayer: {
		{-1},     // non king piece moves forward only
		{-1, +1}, // king piece can move both forward and backward
	},
}

// moveRowDeltasFor returns a list of available movements for piece
// through the board.
// Regular pieces can move only forward while king pieces are allowed
// to move both forward and backward.
func moveRowDeltasFor(piece *Piece) []int {
	if piece == nil {
		return nil
	}

	return moveRowDeltas[piece.Player][piece.King.Index()]
}

// promoteToKing determines whether the given piece can be promoted to king type piece
// promotion happens when piece reaches the opposite end of the board
// and promoted piece can move both forward and backward directions through the board
func promoteToKing(piece *Piece, destination Square) bool {
	if piece == nil || piece.King {
		return false // not valid piece or already a king
	}

	// direction describes the row movement direction for the piece
	directions := moveRowDeltasFor(piece)
	if len(directions) > 1 {
		return false // piece already can move both forward and backward, must be already a king
	}

	// piece can be promoted to king when it reaches the opposite end of the board.
	// Given that direction determines descenting or ascending the row number for given piece
	// assuming following table:
	// piece    destination square    m=destination.row+direction
	//  Red         (7,0)                   7+1=8
	//  Black       (0,3)                   0+(-1)=-1
	//
	// Based on that we can draw conclusion that piece is subject to promotion only when
	// m = 8 or m=-1

	if m := destination.Row + directions[0]; m == -1 || m == 8 {
		return true // piece is reaching the opposite end of the board
	}

	return false
}

// surroundingSquares computes a list of valid diagonally adjacent squares for a given square
// Valid square represent a square that is:
//   - The destination is on the board
//   - The destination square is diagonally adjacent and depending on the piece type is forward/backward
//
// For example:
//
//	  |---|---|---|---|
//	0 | ! |   | ! |   |
//	  |---|---|---|---|
//	1 |   | B |   |   |
//	  |---|---|---|---|
//	2 | ! |   | ! |   |
//	  |---|---|---|---|
//	    0   1   2   3
//
// `!` indicates all diagonally adjacent squares for piece B
// and backward while a regular piece could move forward only.
func surroundingSquares(ctx context.Context, board Board, square Square) (*Piece, []Square) {
	piece := board.Get(ctx, square)
	if piece == nil {
		return nil, nil // TODO
	}

	// directions describes a list of supported forward/backward moves for a given piece
	directions := moveRowDeltasFor(piece)

	// A piece B placed at (1, 1) as per function doc can move:
	//
	// - ( 0, 0 ), row - 1, column - 1
	// - ( 0, 2 ), row - 1, column + 1
	// - ( 2, 0 ), row + 1, column - 1
	// - ( 2, 2 ), row + 1, column + 1
	//
	// Thus, the pattern is:
	//  row = row ± 1
	//  column = column ± 1
	//
	// Logic below computes forward/backward adjacent squares
	var squares []Square
	for _, row := range directions {
		// row specifies backward/forward direction
		// {-1, 1} here describes of a columns to compute diagonal adjacent square
		for _, column := range []int{-1, 1} {
			// construct a diagonal adjacent square based on the Piece
			// coordinates on the board
			square := Square{
				Row:    square.Row + row,
				Column: square.Column + column,
			}

			squares = append(squares, square)
		}
	}

	// Squares valid in terms of geographical coordinates
	// still needs to be filtered out to adhere the game rules:
	//
	// - A square must be within game board bounds:
	// For example a piece located near the edge of the board at (1, 0)
	// will produce out of bounds square at (-1, 2)
	return piece, slices.Collect(func(yield func(Square) bool) {
		for _, s := range squares {
			if !board.IsSquarePlayable(s) {
				continue
			}

			if !yield(s) {
				return
			}
		}
	})
}

// Move represents a single path represented as list of starting and destination squares.
// Note that for capture moves the list does not include opponent's pieces squares.
type Move []Square

// IsEmpty determines whether the move is empty or not.
// A move is considered empty if it does not contain two squares
// as a move must include at least starting and destination squares.
// At this point capture moves with multiple jumps are not supported and thus move path is expected to contain only two squares
func (m Move) IsEmpty() bool {
	return len(m) != 2
}

// Source returns starting position square of the move.
// Returned boolean flag indicates whether source square is available or not
func (m Move) Source() (Square, bool) {
	if m.IsEmpty() {
		return Square{}, false
	}

	return m[0], true
}

// Destination returns destination position square of the move.
// Returned boolean flag indicates whether destination square is available or not
func (m Move) Destination() (Square, bool) {
	if m.IsEmpty() {
		return Square{}, false
	}

	return m[1], true
}

// Moves represents a list of available moves for a given square on the board
type Moves []Move

// Contains determines whether the given move contains in the list of moves.
// A move is considered contained if at least one of the move paths matches the given move path m
func (s Moves) Contains(m Move) bool {
	if s.IsEmpty() {
		return false
	}

	for _, move := range s {
		if slices.Equal(move, m) {
			return true
		}
	}

	return false
}

// IsEmpty determines whether the list of moves is empty or not
func (s Moves) IsEmpty() bool {
	return len(s) == 0
}

// squareSimpleMoves computes a list of available forward/backward adjacent
// squares for given square. Such available squares are called simple moves
// as the piece simply moves forward/backward through the board.
//
// A destination square is available as simple move if:
//   - The destination is on the board
//   - The destination square is diagonally adjacent and forward/backward
//   - The destination square is empty
//
// For example:
//
//	  |---|---|---|---|
//	0 | ! |   | ! |   |
//	  |---|---|---|---|
//	1 |   | B |   |   |
//	  |---|---|---|---|
//	2 | ! |   | ! |   |
//	  |---|---|---|---|
//	    0   1   2   3
//
// `!` indicates the legal destinations for a simple move for piece B
// located at (1,1) and its possible end positions on the board. Note
// that example is based on the king type piece that can move both forward
// and backward while a regular piece could move forward only.
func squareSimpleMoves(ctx context.Context, b Board, player Square) Moves {
	// squares is a list of diagonally adjacent squares
	_, squares := surroundingSquares(ctx, b, player)

	// - A square must be not occupied nor by own or opponent piece
	// For example a piece located at (1, 0) based on the starting position
	// will produce a square located at (2, 1) that is occupied by own piece
	squares = slices.Collect(func(yield func(Square) bool) {
		for _, s := range squares {
			if p := b.Get(ctx, s); p != nil {
				continue
			}

			if !yield(s) {
				return
			}
		}
	})

	// construct moves from available squares
	var moves Moves
	for destination := range slices.Values(squares) {
		moves = append(moves, Move{player, destination})
	}

	return moves
}

// squareCaptureMoves computes a list of available destination squares
// on the board as part of capturing opponent's pieces.
// NOTE that for simplicity it does compute only single step captures and not
// full paths covering branching.
//
// A capture operation describes piece jump action to some destination square
// over opponents piece where destination square adheres following rules:
//   - The destination is on the board
//   - The destination square is diagonally adjacent and forward/backward
//   - Destination square contains an opponent's piece
//   - Diagonally adjacent square beyond the opponent's piece is empty
//
// For example:
//
//	  |---|---|---|---|
//	0 |   | ! |   |   |
//	  |---|---|---|---|
//	1 |   |   | W |   |
//	  |---|---|---|---|
//	2 |   |   |   | ! |
//	  |---|---|---|---|
//	3 |   |   | W |   |
//	  |---|---|---|---|
//	4 |   | B |   |   |
//	  |---|---|---|---|
//	5 |   |   | W |   |
//	  |---|---|---|---|
//	6 |   |   |   | ! |
//	  |---|---|---|---|
//	    0   1   2   3
//
// `!` indicates legal destinations for available two capture moves for piece B
// located at (4,1):
//   - End position at (0,1) after capturing W piece at (3,2)
//   - End position at (6,3) after capturing W piece at (5,2)
//
// Above example demonstrates moves for king type piece that can move both forward/backward
// while regular piece is allowed to move only forward.
func squareCaptureMoves(ctx context.Context, b Board, player Square) Moves {
	// squares is a list of valid diagonally adjacent squares next to the given square.
	// Based on the doc example given the square B at (4,1) squares would be (5,2) and (3,2)
	piece, squares := surroundingSquares(ctx, b, player)
	if piece == nil {
		return nil // early return, nothing to do
	}

	// Filter out empty or occupied by own piece squares
	// Results in squares that are occupied only by opponent's pieces
	squares = slices.Collect(func(yield func(Square) bool) {
		for _, s := range squares {
			if p := b.Get(ctx, s); p == nil || piece.Player == p.Player {
				continue
			}

			if !yield(s) {
				return
			}
		}
	})

	// Compute landing destination for each opponent piece
	// to determine availability of capture move.
	// Capture is available if landing destination square is not occupied.
	var moves Moves
	for _, opponent := range squares {
		// Algorithm to compute destination is derived by observing how piece would move
		// through the board to arrive at its indented destination.
		// Two key components in deriving row and column directions are:
		//
		// - Row direction determines whether piece is moving forward/backward through the board
		// For example: moving up decreases row number while moving down would increase
		// - Column direction determines left or right side that must match player's
		// and opponents diagonal direction as a piece can jump only diagonally
		// For example: B can land only on (2,3) but not (2,1)
		// Having row/column directions it is straightforward to derive final destination square
		//
		// Actual math can be derived from a table simulating capture moves visualised in function docs:
		//
		//    B=player piece W=opponent piece D=destination
		// 1.   (4, 1)          (3,2)           (2,3)
		// 2.   (4, 1)          (5,2)           (6,3)
		//
		//    row direction  column direction        destination
		// 1.   (3-4)=-1        (2-1)=1         (3+(-1), 2+1) = (2, 3)
		// 2.   (5-4)=1         (2-1)=1         (5+1, 2+1) = (6, 3)
		//
		// Thus the pattern is:
		//    row direction  column direction        destination
		//     W.Row-B.Row    W.Column-B.Column (W.Row+rowdir, W.Column+coldir)
		rowdir := opponent.Row - player.Row
		coldir := opponent.Column - player.Column
		destination := NewSquare(rowdir+opponent.Row, coldir+opponent.Column)

		if !b.IsSquarePlayable(destination) {
			continue // landing square must be a playable square
		}

		if b.Get(ctx, destination) != nil {
			continue // landing square is occupied
		}

		// Single step capture
		moves = append(moves, append([]Square{player}, destination))
	}

	return moves
}

func boardCollectMoves(ctx context.Context, b Board, p Player, collectSquareMoves func(ctx context.Context, b Board, player Square) Moves) Moves {
	// implementation simply iterates over all the
	// player pieces on the board and computes moves for each piece.
	// Note: there may be more efficient implementations such as tracking
	var squares []Square // player squares
	b.ForEach(func(s Square, piece *Piece) bool {
		if piece != nil && piece.Player == p {
			squares = append(squares, s)
		}
		return true
	})

	// compute moves moves for each player's piece
	var moves Moves
	for _, s := range squares {
		moves = append(moves, collectSquareMoves(ctx, b, s)...)
	}

	return moves
}

// boardCaptureMoves computes a list of available simple moves for all pieces of the given player on the board
func boardSimpleMoves(ctx context.Context, b Board, p Player) Moves {
	return boardCollectMoves(ctx, b, p, squareSimpleMoves)
}

// boardCaptureMoves computes a list of available capture moves for all pieces of the given player on the board
func boardCaptureMoves(ctx context.Context, b Board, p Player) Moves {
	return boardCollectMoves(ctx, b, p, squareCaptureMoves)
}

// capturedSquare derives capture target square from the given move path.
// For example given a board capture move path [ (4,1), (6,3) ] the function will return (5,2).
// Function does not support multiple jumps and thus move path is expected to contain
// only two squares where the distance is between is one square.
// Client is expected do the rest of the validation to ensure move path is valid capture move.
//
//	  |---|---|---|---|
//	0 |   | ! |   |   |
//	  |---|---|---|---|
//	1 |   |   | W |   |
//	  |---|---|---|---|
//	2 |   |   |   | ! |
//	  |---|---|---|---|
//	3 |   |   | W |   |
//	  |---|---|---|---|
//	4 |   | B |   |   |
//	  |---|---|---|---|
//	5 |   |   | W |   |
//	  |---|---|---|---|
//	6 |   |   |   | ! |
//	  |---|---|---|---|
//	    0   1   2   3
func capturedSquare(move Move) (Square, bool) {
	if move.IsEmpty() {
		return Square{}, false // early return, nothing to do
	}

	// Algorithm to compute capture target is derived by observing how piece is moving
	// through the board.
	// As first step we need to derive row and column directions of the move and
	// secondly apply them to the player piece coordinates to derive capture target coordinates.
	//
	// Actual math can be derived from a table simulating capture moves visualised in function docs:
	//
	//    B=player piece W=opponent piece D=destination
	// 1.   (4, 1)          (3,2)           (2,3)
	// 2.   (4, 1)          (5,2)           (6,3)
	//
	//    row direction  column direction        destination
	// 1.   (2-4)=-2+1=-1    (3-1)=2-1         (4+(-1), 1+1) = (3, 2)
	// 2.   (6-4)=2-1=1      (3-1)=2-1         (4+1, 1+1) = (5, 2)
	//
	// NOTE: Notice how row/columns are adjusted to ensure it's always +/- 1.
	//
	// Thus the pattern is:
	//    row direction  column direction        destination
	//     D.Row-B.Row    D.Column-B.Column (B.Row+rowdir, B.Column+coldir)
	//
	//
	player := move[0]
	destination := move[1]

	// adj is small helper to adjust row and column directions
	// to ensure distance is always +/- 1 as piece can jump only one
	// square over opponent's piece
	adj := func(x int) (int, bool) {
		if x > 0 && x != 2 {
			return 0, false // invalid distance
		}

		if x < 0 && x != -2 {
			return 0, false // invalid distance
		}

		if x > 0 {
			return 1, true
		}

		return -1, true
	}

	rowdir, ok := adj(destination.Row - player.Row)
	if !ok {
		return Square{}, false
	}

	coldir, ok := adj(destination.Column - player.Column)
	if !ok {
		return Square{}, false
	}

	return NewSquare(
		player.Row+rowdir,
		player.Column+coldir,
	), true
}
