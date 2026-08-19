package checkers

import (
	"context"
	"slices"
	"testing"

	"github.com/google/go-cmp/cmp"
)

var (
	// cmpOptBoard is an option that determines whether two Pieces are equal to each other
	cmpOptBoard = cmp.Comparer(func(x, y *Piece) bool {
		if x == nil && y == nil {
			return true // both nil, considered equal
		}

		if x == nil || y == nil {
			return false // one is nil, the other is not, not equal
		}

		return x.String() == y.String()
	})

	// cmpOptSquare is an option that determines whether two squares are equal to each other
	cmpOptSquare = cmp.Comparer(func(x, y Square) bool {
		return x.String() == y.String()
	})
)

// TestNewBoard tests initialization of the new board
// handled by NewBoard function
func TestNewBoard(t *testing.T) {
	board := *new(Board)

	// Manually set up expected starting positions

	// Red Player Pieces
	board[0][0] = nil
	board[0][1] = NewPiece(RedPlayer, NotKing)
	board[0][2] = nil
	board[0][3] = NewPiece(RedPlayer, NotKing)
	board[0][4] = nil
	board[0][5] = NewPiece(RedPlayer, NotKing)
	board[0][6] = nil
	board[0][7] = NewPiece(RedPlayer, NotKing)

	board[1][0] = NewPiece(RedPlayer, NotKing)
	board[1][1] = nil
	board[1][2] = NewPiece(RedPlayer, NotKing)
	board[1][3] = nil
	board[1][4] = NewPiece(RedPlayer, NotKing)
	board[1][5] = nil
	board[1][6] = NewPiece(RedPlayer, NotKing)
	board[1][7] = nil

	board[2][0] = nil
	board[2][1] = NewPiece(RedPlayer, NotKing)
	board[2][2] = nil
	board[2][3] = NewPiece(RedPlayer, NotKing)
	board[2][4] = nil
	board[2][5] = NewPiece(RedPlayer, NotKing)
	board[2][6] = nil
	board[2][7] = NewPiece(RedPlayer, NotKing)

	// Black Player Pieces
	board[5][0] = NewPiece(BlackPlayer, NotKing)
	board[5][1] = nil
	board[5][2] = NewPiece(BlackPlayer, NotKing)
	board[5][3] = nil
	board[5][4] = NewPiece(BlackPlayer, NotKing)
	board[5][5] = nil
	board[5][6] = NewPiece(BlackPlayer, NotKing)
	board[5][7] = nil

	board[6][0] = nil
	board[6][1] = NewPiece(BlackPlayer, NotKing)
	board[6][2] = nil
	board[6][3] = NewPiece(BlackPlayer, NotKing)
	board[6][4] = nil
	board[6][5] = NewPiece(BlackPlayer, NotKing)
	board[6][6] = nil
	board[6][7] = NewPiece(BlackPlayer, NotKing)

	board[7][0] = NewPiece(BlackPlayer, NotKing)
	board[7][1] = nil
	board[7][2] = NewPiece(BlackPlayer, NotKing)
	board[7][3] = nil
	board[7][4] = NewPiece(BlackPlayer, NotKing)
	board[7][5] = nil
	board[7][6] = NewPiece(BlackPlayer, NotKing)
	board[7][7] = nil

	if got := NewBoard(); !cmp.Equal(got, board, cmpOptBoard) {
		t.Fatalf("NewBoard() = %v, want %v", got, board)
	}
}

// TestBoardIsSquarePlayable tests whether the board
// correctly identifies playable squares
func TestBoardIsSquarePlayable(t *testing.T) {
	tests := []struct {
		name    string
		squares []Square
		want    bool
	}{
		{
			name: "All playable squares for 8x8 board",
			squares: []Square{
				{0, 1},
				{0, 3},
				{0, 5},
				{0, 7},
				{1, 0},
				{1, 2},
				{1, 4},
				{1, 6},
				{2, 1},
				{2, 3},
				{2, 5},
				{2, 7},

				{3, 0},
				{3, 2},
				{3, 4},
				{3, 6},
				{4, 1},
				{4, 3},
				{4, 5},
				{4, 7},

				{5, 0},
				{5, 2},
				{5, 4},
				{5, 6},
				{6, 1},
				{6, 3},
				{6, 5},
				{6, 7},
				{7, 0},
				{7, 2},
				{7, 4},
				{7, 6},
			},
			want: true,
		},
		{
			name: "All non playable squares for 8x8 board",
			squares: []Square{
				{0, 0},
				{0, 2},
				{0, 4},
				{0, 6},
				{1, 1},
				{1, 3},
				{1, 5},
				{1, 7},
				{2, 0},
				{2, 2},
				{2, 4},
				{2, 6},

				{3, 1},
				{3, 3},
				{3, 5},
				{3, 7},
				{4, 0},
				{4, 2},
				{4, 4},
				{4, 6},

				{5, 1},
				{5, 3},
				{5, 5},
				{5, 7},
				{6, 0},
				{6, 2},
				{6, 4},
				{6, 6},
				{7, 1},
				{7, 3},
				{7, 5},
				{7, 7},
			},
			want: false,
		},
		{
			name: "Out of bound squares for 8x8 board",
			squares: []Square{
				{-1, 0}, {0, -1}, {8, 0}, {0, 8},
			},
			want: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			board := NewBoard()

			for _, p := range tt.squares {
				if got := board.IsSquarePlayable(p); got != tt.want {
					t.Fatalf(
						"Square at [%d,%d] expected playable: %v",
						p.Row, p.Column, tt.want,
					)
				}
			}
		})
	}
}

// TestBoardSet tests setting a Piece on the board
func TestBoardSet(t *testing.T) {
	tests := []struct {
		name   string
		square Square
		ok     bool
	}{
		{
			name:   "Attempt to set non-playable square",
			square: NewSquare(0, 0),
			ok:     false,
		},
		{
			name:   "Attempt to set out of bounds square",
			square: NewSquare(9, -1),
			ok:     false,
		},
		{
			name:   "Successful attempt",
			square: NewSquare(1, 0),
			ok:     true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			board := NewBoard()
			if _, ok := board.set(tt.square, nil); ok != tt.ok {
				t.Fatalf("Unable to set Piece on board at [%d,%d], expected %v: got %v", tt.square.Row, tt.square.Column, tt.ok, ok)
			}
		})
	}
}

// TestBoardGet tests retrieving a Piece from the board
func TestBoardGet(t *testing.T) {
	tests := []struct {
		name   string
		board  Board
		square Square
		ok     bool
	}{
		{
			name:   "Attempt to get non-playable square",
			board:  NewBoard(),
			square: NewSquare(0, 0),
			ok:     false,
		},
		{
			name:   "Attempt to get out of bounds square",
			board:  NewBoard(),
			square: NewSquare(9, -1),
			ok:     false,
		},
		{
			name:   "Successful attempt",
			board:  NewBoard(),
			square: NewSquare(1, 0),
			ok:     true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if ok := tt.board.Get(context.TODO(), tt.square); (ok != nil) != tt.ok {
				t.Fatalf("Unable to get Piece from board at [%d,%d], expected %v: got %v", tt.square.Row, tt.square.Column, tt.ok, ok)
			}
		})
	}
}

// TestBoardSimpleMove tests moving a Piece through the board with capture moves
func TestBoardSimpleMove(t *testing.T) {
	tests := []struct {
		name       string
		startBoard Board
		endBoard   Board
		move       Move
		error      bool
	}{
		{
			name: "Attempt to move from non-playable square",
			startBoard: func() Board {
				b := NewBoard()
				return b
			}(),
			endBoard: func() Board {
				b := NewBoard()
				return b
			}(),
			move:  Move{{0, 0}, {1, 1}},
			error: true,
		},
		{
			name: "Attempt to move with empty path",
			startBoard: func() Board {
				b := NewBoard()
				return b
			}(),
			endBoard: func() Board {
				b := NewBoard()
				return b
			}(),
			move:  Move{},
			error: true,
		},
		{
			name: "Attempt to move when there are no available moves",
			startBoard: func() Board {
				b := NewBoard()
				return b
			}(),
			endBoard: func() Board {
				b := NewBoard()
				return b
			}(),
			move:  Move{{1, 0}, {2, 1}},
			error: true,
		},
		{
			name: "Attempt to move to not available move",
			startBoard: func() Board {
				b := NewBoard()
				b[2][3], b[3][4] = nil, b[2][3] // swap
				return b
			}(),
			endBoard: func() Board {
				b := NewBoard()
				b[2][3], b[3][4] = nil, b[2][3] // swap
				return b
			}(),
			move:  Move{{2, 5}, {2, 3}},
			error: true,
		},
		{
			name: "Successful move",
			startBoard: func() Board {
				b := NewBoard()
				return b
			}(),
			endBoard: func() Board {
				b := NewBoard()
				b[2][1], b[3][2] = nil, b[2][1] // swap
				return b
			}(),
			move:  Move{{2, 1}, {3, 2}},
			error: false,
		},
		//   |---|---|---|---|---|---|---|---|
		// 0 |   | W |   |   |   | W |   | W |
		//   |---|---|---|---|---|---|---|---|
		// 1 | W |   | W |   | B |   | W |   |
		//   |---|---|---|---|---|---|---|---|
		// 2 |   | W |   | W |   | W |   | W |
		//   |---|---|---|---|---|---|---|---|
		// 3 |   |   |   |   |   |   |   |   |
		//   |---|---|---|---|---|---|---|---|
		// 4 |   |   |   |   |   |   |   |   |
		//   |---|---|---|---|---|---|---|---|
		// 5 | B |   | B |   |   |   | B |   |
		//   |---|---|---|---|---|---|---|---|
		// 6 |   | B |   | B |   | B |   | B |
		//   |---|---|---|---|---|---|---|---|
		// 7 | B |   | B |   | B |   | B |   |
		//   |---|---|---|---|---|---|---|---|
		//     0   1   2   3   4   5   6   7
		{
			name: "Successful move with promotion",
			startBoard: func() Board {
				b := NewBoard()
				b[0][3] = nil                   // free promotion square
				b[5][4], b[1][4] = nil, b[5][4] // swap
				return b
			}(),
			endBoard: func() Board {
				b := NewBoard()
				b[0][3] = NewPiece(BlackPlayer, IsKing) // promote
				b[5][4], b[1][4] = nil, nil             // free previous squares
				return b
			}(),
			move:  Move{{1, 4}, {0, 3}},
			error: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := tt.startBoard.SimpleMove(context.TODO(), tt.move)
			if !cmp.Equal(got, tt.endBoard, cmpOptBoard) {
				t.Fatalf("Unable to move Piece on board, expected board state:\n %v, got:\n %v", tt.endBoard, got)
			}

			if (err != nil) != tt.error {
				t.Fatalf("Unable to move Piece on board from expected error %v: got %v", tt.error, err)
			}
		})
	}
}

// TestBoardCaptureMove tests capture moves
func TestBoardCaptureMove(t *testing.T) {
	tests := []struct {
		name       string
		startBoard Board
		endBoard   Board
		move       Move
		error      bool
	}{
		{
			//   |---|---|---|---|---|---|---|---|
			// 0 |   | W |   | W |   | W |   | W |
			//   |---|---|---|---|---|---|---|---|
			// 1 | W |   | W |   | W |   | W |   |
			//   |---|---|---|---|---|---|---|---|
			// 2 |   |   |   | W |   | W |   | W |
			//   |---|---|---|---|---|---|---|---|
			// 3 |   |   |   |   | ! |   |   |   |
			//   |---|---|---|---|---|---|---|---|
			// 4 |   |   |   | W |   |   |   |   |
			//   |---|---|---|---|---|---|---|---|
			// 5 | B |   | B |   | B |   | B |   |
			//   |---|---|---|---|---|---|---|---|
			// 6 |   | B |   | B |   | B |   | B |
			//   |---|---|---|---|---|---|---|---|
			// 7 | B |   | B |   | B |   | B |   |
			//   |---|---|---|---|---|---|---|---|
			//     0   1   2   3   4   5   6   7
			name: "Successful capture move",
			startBoard: func() Board {
				b := NewBoard()
				b[2][1], b[4][3] = nil, b[2][1] // swap
				return b
			}(),
			endBoard: func() Board {
				b := NewBoard()
				b[2][1] = nil
				b[5][2], b[3][4] = nil, b[5][2] // swap
				return b
			}(),
			move:  Move{{5, 2}, {3, 4}},
			error: false,
		},
		{
			//   |---|---|---|---|---|---|---|---|
			// 0 |   | W |   | W |   | W |   | W |
			//   |---|---|---|---|---|---|---|---|
			// 1 | W |   | W |   | W |   | ! |   |
			//   |---|---|---|---|---|---|---|---|
			// 2 |   |   |   | W |   | W |   | W |
			//   |---|---|---|---|---|---|---|---|
			// 3 |   |   |   |   | ! |   |   |   |
			//   |---|---|---|---|---|---|---|---|
			// 4 |   |   |   | W |   |   |   |   |
			//   |---|---|---|---|---|---|---|---|
			// 5 | B |   | B |   | B |   | B |   |
			//   |---|---|---|---|---|---|---|---|
			// 6 |   | B |   | B |   | B |   | B |
			//   |---|---|---|---|---|---|---|---|
			// 7 | B |   | B |   | B |   | B |   |
			//   |---|---|---|---|---|---|---|---|
			//     0   1   2   3   4   5   6   7
			name: "Successful single step capture move in multi-capture move",
			startBoard: func() Board {
				b := NewBoard()
				b[1][6] = nil                   // omit
				b[2][1], b[4][3] = nil, b[2][1] // swap
				return b
			}(),
			endBoard: func() Board {
				b := NewBoard()
				b[1][6] = nil                   // omit to make identical to start board
				b[2][1] = nil                   // omit to make identical to start board
				b[5][2], b[3][4] = nil, b[5][2] // capture
				return b
			}(),
			move:  Move{{5, 2}, {3, 4}},
			error: false,
		},
		{
			//   |---|---|---|---|---|---|---|---|
			// 0 |   | W |   | W |   | W |   | W |
			//   |---|---|---|---|---|---|---|---|
			// 1 | W |   | W |   | W |   | W |   |
			//   |---|---|---|---|---|---|---|---|
			// 2 |   |   |   | W |   | W |   | W |
			//   |---|---|---|---|---|---|---|---|
			// 3 |   |   |   |   |   |   |   |   |
			//   |---|---|---|---|---|---|---|---|
			// 4 |   |   |   |   |   |   |   |   |
			//   |---|---|---|---|---|---|---|---|
			// 5 | B |   | W |   | B |   | B |   |
			//   |---|---|---|---|---|---|---|---|
			// 6 |   | B |   | B |   | B |   | B |
			//   |---|---|---|---|---|---|---|---|
			// 7 | B |   | B |   | ! |   | B |   |
			//   |---|---|---|---|---|---|---|---|
			//     0   1   2   3   4   5   6   7
			name: "Successful capture move with promotion to king",
			startBoard: func() Board {
				b := NewBoard()
				b[2][1], b[5][2] = nil, b[2][1] // swap Red (2,1) with (5,2)
				b[7][4] = nil                   // free capture destination
				return b
			}(),
			endBoard: func() Board {
				b := NewBoard()
				b[2][1], b[5][2] = nil, nil           // free Red squares
				b[6][3] = nil                         // omit captured piece
				b[7][4] = NewPiece(RedPlayer, IsKing) // promote to king
				return b
			}(),
			move:  Move{{5, 2}, {7, 4}},
			error: false,
		},
		{
			name: "Attempt to capture from non-playable square",
			startBoard: func() Board {
				b := NewBoard()
				return b
			}(),
			endBoard: func() Board {
				b := NewBoard()
				return b
			}(),
			move:  Move{{0, 0}, {2, 2}},
			error: true,
		},
		{
			name: "Attempt to capture with empty path",
			startBoard: func() Board {
				return NewBoard()
			}(),
			endBoard: func() Board {
				return NewBoard()
			}(),
			move:  Move{},
			error: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := tt.startBoard.CaptureMove(context.TODO(), tt.move)
			if !cmp.Equal(got, tt.endBoard, cmpOptBoard) {
				t.Fatalf("Unable to capture Piece on board, start board:\n%v\nexpected board state:\n%v\ngot:\n%v\n%v", tt.startBoard, tt.endBoard, got, err)
			}

			if (err != nil) != tt.error {
				t.Fatalf("Unable to capture Piece on board from expected error %v: got %v", tt.error, err)
			}
		})
	}
}

func TestPlayerSquares(t *testing.T) {
	tests := []struct {
		name    string
		player  Player
		board   Board
		squares []Square
	}{
		{
			name:   "New board, R squares",
			board:  NewBoard(),
			player: RedPlayer,
			squares: []Square{
				NewSquare(0, 1),
				NewSquare(0, 3),
				NewSquare(0, 5),
				NewSquare(0, 7),
				NewSquare(1, 0),
				NewSquare(1, 2),
				NewSquare(1, 4),
				NewSquare(1, 6),
				NewSquare(2, 1),
				NewSquare(2, 3),
				NewSquare(2, 5),
				NewSquare(2, 7),
			},
		},
		{
			name:   "New board, B squares",
			board:  NewBoard(),
			player: BlackPlayer,
			squares: []Square{
				NewSquare(5, 0),
				NewSquare(5, 2),
				NewSquare(5, 4),
				NewSquare(5, 6),
				NewSquare(6, 1),
				NewSquare(6, 3),
				NewSquare(6, 5),
				NewSquare(6, 7),
				NewSquare(7, 0),
				NewSquare(7, 2),
				NewSquare(7, 4),
				NewSquare(7, 6),
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.board.playerSquares(context.Background(), tt.player); !slices.Equal(got, tt.squares) {
				t.Fatalf("got boardPlayerSquares = %v, want %v", got, tt.squares)
			}
		})
	}
}
