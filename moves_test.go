package checkers

import (
	"context"
	"testing"

	"github.com/google/go-cmp/cmp"
)

func TestPromoteToKing(t *testing.T) {
	tests := []struct {
		name        string
		piece       *Piece
		destination Square
		want        bool
	}{
		{
			name:        "Black player's regular piece at its side of the board on the first row",
			piece:       NewPiece(BlackPlayer, NotKing),
			destination: NewSquare(7, 0),
			want:        false,
		},
		{
			name:        "Black player's regular piece at its side of the board on the second row",
			piece:       NewPiece(BlackPlayer, NotKing),
			destination: NewSquare(6, 3),
			want:        false,
		},
		{
			name:        "Black player's regular piece at opponents side of the board on the second row",
			piece:       NewPiece(BlackPlayer, NotKing),
			destination: NewSquare(1, 4),
			want:        false,
		},
		{
			name:        "Black player's regular piece at opponents side of the board on the first row",
			piece:       NewPiece(BlackPlayer, NotKing),
			destination: NewSquare(0, 5),
			want:        true,
		},
		{
			name:        "Red player's regular piece at its side of the board on the first row",
			piece:       NewPiece(RedPlayer, NotKing),
			destination: NewSquare(0, 1),
			want:        false,
		},
		{
			name:        "Red player's regular piece at its side of the board on the second row",
			piece:       NewPiece(RedPlayer, NotKing),
			destination: NewSquare(1, 0),
			want:        false,
		},
		{
			name:        "Red player's regular piece at opponents side of the board on the second row",
			piece:       NewPiece(RedPlayer, NotKing),
			destination: NewSquare(6, 3),
			want:        false,
		},
		{
			name:        "Red player's regular piece at opponents side of the board on the first row",
			piece:       NewPiece(RedPlayer, NotKing),
			destination: NewSquare(7, 6),
			want:        true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := promoteToKing(tt.piece, tt.destination); got != tt.want {
				t.Fatalf("got promote to king = %v, want %v", got, tt.want)
			}
		})
	}
}

// TestSurroundingSquares tests the surroundingSquares function
func TestSurroundingSquares(t *testing.T) {
	tests := []struct {
		name   string
		board  Board
		square Square
		want   []Square
	}{
		{
			name: "Red player's regular piece at (2, 7)",
			board: func() Board {
				return NewBoard()
			}(),
			square: NewSquare(2, 7),
			want: []Square{
				{3, 6},
			},
		},
		{
			name: "Red player's king piece at (2, 7)",
			board: func() Board {
				b := NewBoard()
				b[2][7] = NewPiece(RedPlayer, IsKing)
				return b
			}(),
			square: NewSquare(2, 7),
			want: []Square{
				{3, 6},
				{1, 6},
			},
		},
		{
			name: "Black player's regular piece at (5, 2)",
			board: func() Board {
				return NewBoard()
			}(),
			square: NewSquare(5, 2),
			want: []Square{
				{4, 1},
				{4, 3},
			},
		},
		{
			name: "Black player's king piece at (6, 3)",
			board: func() Board {
				b := NewBoard()
				b[6][3] = NewPiece(BlackPlayer, IsKing)
				return b
			}(),
			square: NewSquare(6, 3),
			want: []Square{
				{5, 2},
				{5, 4},
				{7, 2},
				{7, 4},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, got := surroundingSquares(context.TODO(), tt.board, tt.square); !cmp.Equal(got, tt.want) {
				t.Fatalf("got surrounding squares = %v, want %v", got, tt.want)
			}
		})
	}
}

// TestSquareSimpleMoves tests simple moves computation.
func TestSquareSimpleMoves(t *testing.T) {
	tests := []struct {
		name  string
		setup func() (Board, Square)
		want  Moves
	}{
		{
			name: "Red player's edge Piece with no available moves",
			setup: func() (Board, Square) {
				return NewBoard(), NewSquare(1, 0)
			},
			want: nil,
		},
		{
			name: "Black player's edge Piece with no available moves",
			setup: func() (Board, Square) {
				return NewBoard(), NewSquare(6, 7)
			},
			want: nil,
		},
		{
			name: "Red player's regular piece simple move with available single square",
			setup: func() (Board, Square) {
				return NewBoard(), NewSquare(2, 7)
			},
			want: Moves{
				{
					{2, 7},
					{3, 6},
				},
			},
		},
		{
			name: "Black player's regular piece simple move with available two squares",
			setup: func() (Board, Square) {
				return NewBoard(), NewSquare(5, 2)
			},
			want: Moves{
				{
					{5, 2},
					{4, 1},
				},
				{
					{5, 2},
					{4, 3},
				},
			},
		},
		{
			name: "Red player's king piece simple move with available single square",
			setup: func() (Board, Square) {
				board := NewBoard()
				square := NewSquare(2, 7)

				var ok bool
				board, ok = board.set(square, NewPiece(RedPlayer, IsKing))
				if !ok {
					t.Fatalf("unable to place a piece on board")
				}
				return board, square
			},
			want: Moves{
				{
					{2, 7},
					{3, 6},
				},
			},
		},
		{
			name: "Black player's king piece simple move with available three squares",
			setup: func() (Board, Square) {
				board := NewBoard()

				// move piece from (5, 2) to (4, 1) and promote to a king
				board[5][2] = nil
				board[4][1] = NewPiece(BlackPlayer, IsKing)

				return board, NewSquare(4, 1)
			},
			want: Moves{
				{
					{4, 1},
					{3, 0},
				},
				{
					{4, 1},
					{3, 2},
				},
				{
					{4, 1},
					{5, 2},
				},
			},
		},
		{
			name: "Black player's king piece simple move square occupied by opponents piece",
			setup: func() (Board, Square) {
				board := *new(Board) // empty

				// black player's king
				board[4][3] = NewPiece(BlackPlayer, IsKing)
				board[5][2] = NewPiece(RedPlayer, IsKing)

				return board, NewSquare(4, 3)
			},
			want: Moves{
				{
					{4, 3},
					{3, 2},
				},
				{
					{4, 3},
					{3, 4},
				},
				{
					{4, 3},
					{5, 4},
				},
			}, // note there's no occupied {5, 2}
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			board, square := tt.setup()
			if got := squareSimpleMoves(context.TODO(), board, square); !cmp.Equal(got, tt.want, cmpOptSquare) {
				t.Fatalf("got squares = %v, want %v", got, tt.want)
			}
		})
	}
}

// TestSquareCaptureMoves tests capture moves computation.
func TestSquareCaptureMoves(t *testing.T) {
	tests := []struct {
		name  string
		setup func() (Board, Square)
		want  Moves
	}{
		{
			//    |---|---|---|---|---|---|---|---|
			//  0 |   |   |   |   |   |   |   |   |
			//    |---|---|---|---|---|---|---|---|
			//  1 |   |   |   |   |   |   |   |   |
			//    |---|---|---|---|---|---|---|---|
			//  2 |   | ! |   |   |   | ! |   |   |
			//    |---|---|---|---|---|---|---|---|
			//  3 |   |   | W |   | W |   |   |   |
			//    |---|---|---|---|---|---|---|---|
			//  4 |   |   |   | B |   |   |   |   |
			//    |---|---|---|---|---|---|---|---|
			//  5 |   |   | W |   | W |   |   |   |
			//    |---|---|---|---|---|---|---|---|
			//  6 |   | ! |   |   |   | ! |   |   |
			//    |---|---|---|---|---|---|---|---|
			//  7 |   |   |   |   |   |   |   |   |
			//    |---|---|---|---|---|---|---|---|
			//      0   1   2   3   4   5   6   7
			name: "Single step captures for a king type piece",
			setup: func() (Board, Square) {
				board := *new(Board) // empty

				board[3][2] = NewPiece(RedPlayer, NotKing)
				board[3][4] = NewPiece(RedPlayer, NotKing)
				board[4][3] = NewPiece(BlackPlayer, IsKing)
				board[5][2] = NewPiece(RedPlayer, NotKing)
				board[5][4] = NewPiece(RedPlayer, NotKing)

				return board, NewSquare(4, 3)
			},
			want: Moves{
				{
					{4, 3},
					{2, 1},
				},
				{
					{4, 3},
					{2, 5},
				},
				{
					{4, 3},
					{6, 1},
				},
				{
					{4, 3},
					{6, 5},
				},
			},
		},
		{
			//    |---|---|---|---|---|---|---|---|
			//  0 |   | R |   | B |   |   |   |   |
			//    |---|---|---|---|---|---|---|---|
			//  1 |   |   | B |   |   |   |   |   |
			//    |---|---|---|---|---|---|---|---|
			//  2 |   | R |   |   |   |   |   |   |
			//    |---|---|---|---|---|---|---|---|
			//  3 |   |   |   |   |   |   |   |   |
			//    |---|---|---|---|---|---|---|---|
			//      0   1   2   3   4   5   6   7
			name: "Single step captures edge cases: out of bounds",
			setup: func() (Board, Square) {
				board := *new(Board) // empty

				board[0][1] = NewPiece(RedPlayer, NotKing)   // out of bounds
				board[0][3] = NewPiece(BlackPlayer, NotKing) // out of bounds
				board[1][2] = NewPiece(BlackPlayer, IsKing)  // it's a king
				board[2][1] = NewPiece(RedPlayer, NotKing)   // only this can be captured

				return board, NewSquare(1, 2)
			},

			want: Moves{
				{
					{1, 2},
					{3, 0},
				},
			},
		},
		{
			//    |---|---|---|---|---|---|---|---|
			//  0 |   |   |   | ! |   |   |   |   |
			//    |---|---|---|---|---|---|---|---|
			//  1 |   |   |   |   | W |   |   |   |
			//    |---|---|---|---|---|---|---|---|
			//  2 |   |   |   |   |   | ! |   |   |
			//    |---|---|---|---|---|---|---|---|
			//  3 |   |   |   |   | W |   |   |   |
			//    |---|---|---|---|---|---|---|---|
			//  4 |   |   |   | B |   |   |   |   |
			//    |---|---|---|---|---|---|---|---|
			//  5 |   |   |   |   |   |   |   |   |
			//    |---|---|---|---|---|---|---|---|
			//  6 |   |   |   |   |   |   |   |   |
			//    |---|---|---|---|---|---|---|---|
			//  7 |   |   |   |   |   |   |   |   |
			//    |---|---|---|---|---|---|---|---|
			//      0   1   2   3   4   5   6   7
			name: "No multi step captures for a king type piece",
			setup: func() (Board, Square) {
				board := *new(Board) // empty

				board[1][4] = NewPiece(RedPlayer, NotKing)
				board[3][4] = NewPiece(RedPlayer, NotKing)
				board[4][3] = NewPiece(BlackPlayer, IsKing)

				return board, NewSquare(4, 3)
			},
			want: Moves{
				{
					{4, 3},
					{2, 5},
					// {0, 3}, - engine computes only single step capture moves
				},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			board, square := tt.setup()
			if got := squareCaptureMoves(context.TODO(), board, square); !cmp.Equal(got, tt.want, cmpOptSquare) {
				t.Fatalf("got squares = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestBoardCaptureMoves(t *testing.T) {
	tests := []struct {
		name   string
		player Player
		board  Board
		square Square
		want   Moves
	}{
		{
			//   |---|---|---|---|---|---|---|---|
			// 0 |   | W |   | W |   | W |   | W |
			//   |---|---|---|---|---|---|---|---|
			// 1 | W |   | W |   | W |   | W |   |
			//   |---|---|---|---|---|---|---|---|
			// 2 |   |   |   |   |   | W |   | W |
			//   |---|---|---|---|---|---|---|---|
			// 3 |   |   | W |   | ! |   | ! |   |
			//   |---|---|---|---|---|---|---|---|
			// 4 |   | B |   |   |   | W |   |   |
			//   |---|---|---|---|---|---|---|---|
			// 5 | B |   |   |   | B |   | B |   |
			//   |---|---|---|---|---|---|---|---|
			// 6 |   | B |   | B |   | B |   | B |
			//   |---|---|---|---|---|---|---|---|
			// 7 | B |   | B |   | B |   | B |   |
			//   |---|---|---|---|---|---|---|---|
			//     0   1   2   3   4   5   6   7
			//    ! - piece to move
			name:   "Attempt to simple move when captures are mandatory",
			player: BlackPlayer,
			board: func() Board {
				board := NewBoard()
				// set up a captures at:
				// (5,4) -> (3,6)
				// (5,6) -> (3,4)
				board[2][3], board[4][5] = nil, board[2][3]

				// set up capture at (4,1) -> (2, 3)
				board[5][2], board[4][1] = nil, board[5][2] // swap
				board[2][1], board[3][2] = nil, board[2][1] // swap
				return board
			}(),
			want: Moves{
				{
					{4, 1},
					{2, 3},
				},
				{
					{5, 4},
					{3, 6},
				},
				{
					{5, 6},
					{3, 4},
				},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := boardCaptureMoves(context.TODO(), tt.board, tt.player); !cmp.Equal(got, tt.want, cmpOptSquare) {
				t.Fatalf("got moves = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestBoardSimpleMoves(t *testing.T) {
	tests := []struct {
		name   string
		player Player
		board  Board
		square Square
		want   Moves
	}{
		{
			//   |---|---|---|---|---|---|---|---|
			// 0 |   | W |   | W |   | W |   | W |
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
			//    ! - piece to move
			name:   "New board, simple moves for R player",
			player: RedPlayer,
			board: func() Board {
				return NewBoard()
			}(),
			want: Moves{
				{
					{2, 1},
					{3, 0},
				},
				{
					{2, 1},
					{3, 2},
				},
				{
					{2, 3},
					{3, 2},
				},
				{
					{2, 3},
					{3, 4},
				},
				{
					{2, 5},
					{3, 4},
				},
				{
					{2, 5},
					{3, 6},
				},
				{
					{2, 7},
					{3, 6},
				},
			},
		},
		{
			//   |---|---|---|---|---|---|---|---|
			// 0 |   | W |   | W |   | W |   | W |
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
			//    ! - piece to move
			name:   "New board, simple moves for B player",
			player: BlackPlayer,
			board: func() Board {
				return NewBoard()
			}(),
			want: Moves{
				{
					{5, 0},
					{4, 1},
				},
				{
					{5, 2},
					{4, 1},
				},
				{
					{5, 2},
					{4, 3},
				},
				{
					{5, 4},
					{4, 3},
				},
				{
					{5, 4},
					{4, 5},
				},
				{
					{5, 6},
					{4, 5},
				},
				{
					{5, 6},
					{4, 7},
				},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := boardSimpleMoves(context.TODO(), tt.board, tt.player); !cmp.Equal(got, tt.want, cmpOptSquare) {
				t.Fatalf("got moves = %v, want %v", got, tt.want)
			}
		})
	}
}

// TestCapturedSquare tests captured square computation
func TestCapturedSquare(t *testing.T) {
	tests := []struct {
		name string
		move Move
		want Square
		ok   bool
	}{
		{
			name: "Capture from top-left to bottom-right",
			move: Move{
				{2, 3},
				{4, 5},
			},
			want: Square{3, 4},
			ok:   true,
		},
		{
			name: "Capture from top-right to bottom-left",
			move: Move{
				{2, 5},
				{4, 3},
			},
			want: Square{3, 4},
			ok:   true,
		},
		{
			name: "Capture from bottom-left to top-right",
			move: Move{
				{5, 2},
				{3, 4},
			},
			want: Square{4, 3},
			ok:   true,
		},
		{
			name: "Capture from bottom-right to top-left",
			move: Move{
				{5, 4},
				{3, 2},
			},
			want: Square{4, 3},
			ok:   true,
		},
		{
			name: "Invalid move with no capture",
			move: Move{
				{2, 3},
				{3, 4},
			},
			want: Square{},
			ok:   false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got, ok := capturedSquare(tt.move); got != tt.want || ok != tt.ok {
				t.Fatalf("got captured square = %v, want %v, got ok = %v, want %v", got, tt.want, ok, tt.ok)
			}
		})
	}
}

// TestMovesContains tests the Contains method of Moves type
func TestMovesContains(t *testing.T) {
	tests := []struct {
		name  string
		moves Moves
		move  Move
		want  bool
	}{
		{
			name:  "Empty moves list",
			moves: Moves{
				// empty
			},
			move: Move{
				{2, 3},
				{3, 4},
			},
			want: false,
		},
		{
			name: "Move is contained in moves list",
			moves: Moves{
				{
					{2, 3},
					{3, 4},
				},
				{
					{4, 5},
					{5, 6},
				},
				{
					{6, 5},
					{7, 0},
				},
			},
			move: Move{
				{4, 5},
				{5, 6},
			},
			want: true,
		},
		{
			name: "Move is not contained in moves list",
			moves: Moves{
				{
					{2, 3},
					{3, 4},
				},
				{
					{4, 5},
					{5, 6},
				},
				{
					{6, 5},
					{7, 0},
				},
			},
			move: Move{
				{1, 2},
				{3, 4},
			},
			want: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.moves.Contains(tt.move); got != tt.want {
				t.Fatalf("got Contains = %v, want %v", got, tt.want)
			}
		})
	}
}
