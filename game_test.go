package checkers

import (
	"context"
	"testing"

	"github.com/google/go-cmp/cmp"
)

func TestGameSimpleMove(t *testing.T) {
	tests := []struct {
		name  string
		game  *Game
		move  Move
		error bool
	}{
		{
			//   |---|---|---|---|---|---|---|---|
			// 0 |   | W |   | W |   | W |   | W |
			//   |---|---|---|---|---|---|---|---|
			// 1 | W |   | W |   | W |   | W |   |
			//   |---|---|---|---|---|---|---|---|
			// 2 |   | W |   |   |   | W |   | W |
			//   |---|---|---|---|---|---|---|---|
			// 3 |   |   |   |   | ! |   | ! |   |
			//   |---|---|---|---|---|---|---|---|
			// 4 |   |   |   |   |   | W |   |   |
			//   |---|---|---|---|---|---|---|---|
			// 5 | B |   | B |   | B |   | B |   |
			//   |---|---|---|---|---|---|---|---|
			// 6 |   | B |   | B |   | B |   | B |
			//   |---|---|---|---|---|---|---|---|
			// 7 | B |   | B |   | B |   | B |   |
			//   |---|---|---|---|---|---|---|---|
			//     0   1   2   3   4   5   6   7
			//    ! - pieces destination squares for the moves
			name: "Attempt to simple move when captures are not mandatory but available",
			game: func() *Game {
				rules := NewRules(NewRuleIsCapturesMandatory(false))
				board := NewBoard()
				board[2][3], board[4][5] = nil, board[2][3] // set up a capture at (4,5)
				return &Game{
					board: board,
					rules: rules,
					turn:  BlackPlayer, // Dark color starts
				}
			}(),
			move:  Move{{5, 2}, {4, 1}},
			error: false,
		},
		{
			//   |---|---|---|---|---|---|---|---|
			// 0 |   | W |   | W |   | W |   | W |
			//   |---|---|---|---|---|---|---|---|
			// 1 | W |   | W |   | W |   | W |   |
			//   |---|---|---|---|---|---|---|---|
			// 2 |   | W |   |   |   | W |   | W |
			//   |---|---|---|---|---|---|---|---|
			// 3 |   |   |   |   | ! |   | ! |   |
			//   |---|---|---|---|---|---|---|---|
			// 4 |   |   |   |   |   | W |   |   |
			//   |---|---|---|---|---|---|---|---|
			// 5 | B |   | B |   | B |   | B |   |
			//   |---|---|---|---|---|---|---|---|
			// 6 |   | B |   | B |   | B |   | B |
			//   |---|---|---|---|---|---|---|---|
			// 7 | B |   | B |   | B |   | B |   |
			//   |---|---|---|---|---|---|---|---|
			//     0   1   2   3   4   5   6   7
			//    ! - pieces destination squares for the moves
			name: "Attempt to simple move when captures are mandatory",
			game: func() *Game {
				rules := NewRules(NewRuleIsCapturesMandatory(true))
				board := NewBoard()
				board[2][3], board[4][5] = nil, board[2][3] // set up a capture at (4,5)
				return &Game{
					board: board,
					rules: rules,
					turn:  BlackPlayer, // Dark color starts
				}
			}(),
			move:  Move{{5, 2}, {4, 1}},
			error: true,
		},
		{
			//   |---|---|---|---|---|---|---|---|
			// 0 |   | W |   | W |   | W |   | W |
			//   |---|---|---|---|---|---|---|---|
			// 1 | W |   | W |   | W |   | W |   |
			//   |---|---|---|---|---|---|---|---|
			// 2 |   | W |   |   |   | W |   | W |
			//   |---|---|---|---|---|---|---|---|
			// 3 |   |   |   |   |   |   | ! |   |
			//   |---|---|---|---|---|---|---|---|
			// 4 |   |   |   |   |   | W |   |   |
			//   |---|---|---|---|---|---|---|---|
			// 5 | B |   | B |   | B |   | B |   |
			//   |---|---|---|---|---|---|---|---|
			// 6 |   | B |   | B |   | B |   | B |
			//   |---|---|---|---|---|---|---|---|
			// 7 | B |   | B |   | B |   | B |   |
			//   |---|---|---|---|---|---|---|---|
			//     0   1   2   3   4   5   6   7
			//    ! - destination square for the capture move
			name: "Attempt to capture move as simple move",
			game: func() *Game {
				rules := NewRules(NewRuleIsCapturesMandatory(true))
				board := NewBoard()
				board[2][3], board[4][5] = nil, board[2][3] // set up a capture at (4,5)
				return &Game{
					board: board,
					rules: rules,
					turn:  BlackPlayer, // Dark color starts
				}
			}(),
			move:  Move{{5, 4}, {3, 6}},
			error: true,
		},
		{
			//   |---|---|---|---|---|---|---|---|
			// 0 |   | W |   | W |   | W |   | W |
			//   |---|---|---|---|---|---|---|---|
			// 1 | W |   | W |   | W |   | W |   |
			//   |---|---|---|---|---|---|---|---|
			// 2 |   |   |   | W |   | W |   | W |
			//   |---|---|---|---|---|---|---|---|
			// 3 | W |   |   |   |   |   |   |   |
			//   |---|---|---|---|---|---|---|---|
			// 4 |   | ! |   |   |   |   |   |   |
			//   |---|---|---|---|---|---|---|---|
			// 5 | B |   | B |   | B |   | B |   |
			//   |---|---|---|---|---|---|---|---|
			// 6 |   | B |   | B |   | B |   | B |
			//   |---|---|---|---|---|---|---|---|
			// 7 | B |   | B |   | B |   | B |   |
			//   |---|---|---|---|---|---|---|---|
			//     0   1   2   3   4   5   6   7
			//    ! - piece to move
			name: "Attempt to simple move with captures are mandatory but no capture available",
			game: func() *Game {
				rules := NewRules(NewRuleIsCapturesMandatory(true))
				board := NewBoard()
				board[2][1], board[3][0] = nil, board[2][1] // swap
				return &Game{
					board: board,
					rules: rules,
					turn:  RedPlayer, // Red color starts
				}
			}(),
			move:  Move{{3, 0}, {4, 1}},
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
			// 3 | W | ! |   |   |   |   |   |   |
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
			name: "Attempt not available simple move",
			game: func() *Game {
				rules := NewRules(NewRuleIsCapturesMandatory(true))
				board := NewBoard()
				board[2][1], board[3][0] = nil, board[2][1] // swap
				return &Game{
					board: board,
					rules: rules,
					turn:  RedPlayer, // Red color starts
				}
			}(),
			move:  Move{{2, 3}, {3, 1}},
			error: true,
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
			name: "Attempt simple move on finished game",
			game: func() *Game {
				return &Game{
					board:  NewBoard(),
					rules:  NewRules(NewRuleIsCapturesMandatory(true)),
					status: GameStatusFinished,
					turn:   RedPlayer, // Red color starts
				}
			}(),
			move:  Move{{2, 1}, {3, 0}},
			error: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.game.SimpleMove(context.TODO(), tt.move)
			if (err != nil) != tt.error {
				t.Errorf("Game.SimpleMove(%v) error = %v, want error: %v", tt.move, err, tt.error)
			}
		})
	}
}

func TestGameCaptureMove(t *testing.T) {
	tests := []struct {
		name  string
		game  *Game
		move  Move
		error bool
	}{
		{
			//   |---|---|---|---|---|---|---|---|
			// 0 |   | W |   | W |   | W |   | W |
			//   |---|---|---|---|---|---|---|---|
			// 1 | W |   | W |   | W |   | W |   |
			//   |---|---|---|---|---|---|---|---|
			// 2 |   | W |   |   |   | W |   | W |
			//   |---|---|---|---|---|---|---|---|
			// 3 |   |   |   |   | ! |   | ! |   |
			//   |---|---|---|---|---|---|---|---|
			// 4 |   |   |   |   |   | W |   |   |
			//   |---|---|---|---|---|---|---|---|
			// 5 | B |   | B |   | B |   | B |   |
			//   |---|---|---|---|---|---|---|---|
			// 6 |   | B |   | B |   | B |   | B |
			//   |---|---|---|---|---|---|---|---|
			// 7 | B |   | B |   | B |   | B |   |
			//   |---|---|---|---|---|---|---|---|
			//     0   1   2   3   4   5   6   7
			//    ! - pieces destination squares for the moves
			name: "Attempt capture move when simple are available but not mandatory",
			game: func() *Game {
				rules := NewRules(NewRuleIsCapturesMandatory(false))
				board := NewBoard()
				board[2][3], board[4][5] = nil, board[2][3] // set up a capture at (4,5)
				return &Game{
					board: board,
					rules: rules,
					turn:  BlackPlayer, // Dark color starts
				}
			}(),
			move:  Move{{5, 4}, {3, 6}},
			error: false,
		},
		{
			//   |---|---|---|---|---|---|---|---|
			// 0 |   | W |   | W |   | W |   | W |
			//   |---|---|---|---|---|---|---|---|
			// 1 | W |   | W |   | W |   | W |   |
			//   |---|---|---|---|---|---|---|---|
			// 2 |   | W |   |   |   | W |   | W |
			//   |---|---|---|---|---|---|---|---|
			// 3 |   |   |   |   |   |   | ! |   |
			//   |---|---|---|---|---|---|---|---|
			// 4 |   |   |   |   |   | W |   |   |
			//   |---|---|---|---|---|---|---|---|
			// 5 | B |   | B |   | B |   | B |   |
			//   |---|---|---|---|---|---|---|---|
			// 6 |   | B |   | B |   | B |   | B |
			//   |---|---|---|---|---|---|---|---|
			// 7 | B |   | B |   | B |   | B |   |
			//   |---|---|---|---|---|---|---|---|
			//     0   1   2   3   4   5   6   7
			//    ! - destination square for the capture move
			name: "Attempt to simple move as capture move",
			game: func() *Game {
				rules := NewRules(NewRuleIsCapturesMandatory(false))
				board := NewBoard()
				board[2][3], board[4][5] = nil, board[2][3] // set up a capture at (4,5)
				return &Game{
					board: board,
					rules: rules,
					turn:  BlackPlayer, // Dark color starts
				}
			}(),
			move:  Move{{5, 6}, {4, 7}},
			error: true,
		},
		{
			//   |---|---|---|---|---|---|---|---|
			// 0 |   | W |   | W |   | W |   | W |
			//   |---|---|---|---|---|---|---|---|
			// 1 | W |   | W |   | W |   | W |   |
			//   |---|---|---|---|---|---|---|---|
			// 2 |   | W |   |   |   | W |   | W |
			//   |---|---|---|---|---|---|---|---|
			// 3 |   |   |   |   | ! |   | ! |   |
			//   |---|---|---|---|---|---|---|---|
			// 4 |   |   |   |   |   | W |   |   |
			//   |---|---|---|---|---|---|---|---|
			// 5 | B |   | B |   | B |   | B |   |
			//   |---|---|---|---|---|---|---|---|
			// 6 |   | B |   | B |   | B |   | B |
			//   |---|---|---|---|---|---|---|---|
			// 7 | B |   | B |   | B |   | B |   |
			//   |---|---|---|---|---|---|---|---|
			//     0   1   2   3   4   5   6   7
			//    ! - pieces destination squares for the moves
			name: "Attempt capture move on finished game",
			game: func() *Game {
				rules := NewRules(NewRuleIsCapturesMandatory(false))
				board := NewBoard()
				board[2][3], board[4][5] = nil, board[2][3] // set up a capture at (4,5)
				return &Game{
					board:  board,
					rules:  rules,
					turn:   BlackPlayer, // Dark color starts
					status: GameStatusFinished,
				}
			}(),
			move:  Move{{5, 4}, {3, 6}},
			error: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.game.CaptureMove(context.TODO(), tt.move)
			if (err != nil) != tt.error {
				t.Errorf("Game.Capture(%v) error = %v, want error: %v", tt.move, err, tt.error)
			}
		})
	}
}

func TestGameMoves(t *testing.T) {
	tests := []struct {
		name   string
		game   *Game
		square Square
		moves  GameMoves
		error  bool
	}{
		{
			//   |---|---|---|---|---|---|---|---|
			// 0 |   | W |   | W |   | W |   | W |
			//   |---|---|---|---|---|---|---|---|
			// 1 | W |   | W |   | W |   | W |   |
			//   |---|---|---|---|---|---|---|---|
			// 2 |   | W |   | W |   | W |   | W |
			//   |---|---|---|---|---|---|---|---|
			// 3 |   |   |   |   | B |   |   |   |
			//   |---|---|---|---|---|---|---|---|
			// 4 |   |   |   | ! |   | ! |   |   |
			//   |---|---|---|---|---|---|---|---|
			// 5 | B |   | B |   | B |   |   |   |
			//   |---|---|---|---|---|---|---|---|
			// 6 |   | B |   | B |   | B |   | B |
			//   |---|---|---|---|---|---|---|---|
			// 7 | B |   | B |   | B |   | B |   |
			//   |---|---|---|---|---|---|---|---|
			//     0   1   2   3   4   5   6   7
			//    ! - piece to move
			name: "List of possible moves when captures are mandatory",
			game: func() *Game {
				rules := NewRules(NewRuleIsCapturesMandatory(true))
				board := NewBoard()
				board[5][6], board[3][4] = nil, board[5][6] // set up capture piece at (3,4)
				return &Game{
					board: board,
					rules: rules,
					turn:  RedPlayer, // Red color starts
				}
			}(),
			square: Square{2, 7}, // compute moves for a piece that has no capture available
			moves: NewGameMoves(
				nil,
				Moves{
					{{2, 3}, {4, 5}}, // capture move available
					{{2, 5}, {4, 3}}, // capture move available
				},
			),
		},
		{
			//   |---|---|---|---|---|---|---|---|
			// 0 |   | W |   | W |   | W |   | W |
			//   |---|---|---|---|---|---|---|---|
			// 1 | W |   | W |   | W |   | W |   |
			//   |---|---|---|---|---|---|---|---|
			// 2 |   | W |   | W |   | W |   | W |
			//   |---|---|---|---|---|---|---|---|
			// 3 |   |   |   |   | B |   | ! |   |
			//   |---|---|---|---|---|---|---|---|
			// 4 |   |   |   | ! |   |   |   |   |
			//   |---|---|---|---|---|---|---|---|
			// 5 | B |   | B |   | B |   |   |   |
			//   |---|---|---|---|---|---|---|---|
			// 6 |   | B |   | B |   | B |   | B |
			//   |---|---|---|---|---|---|---|---|
			// 7 | B |   | B |   | B |   | B |   |
			//   |---|---|---|---|---|---|---|---|
			//     0   1   2   3   4   5   6   7
			//    ! - piece to move
			name: "List of possible moves when captures are NOT mandatory",
			game: func() *Game {
				rules := NewRules(NewRuleIsCapturesMandatory(false))
				board := NewBoard()
				board[5][6], board[3][4] = nil, board[5][6] // set up capture piece at (3,4)
				return &Game{
					board: board,
					rules: rules,
					turn:  RedPlayer, // Red color starts
				}
			}(),
			square: Square{2, 5}, // compute moves for a piece that has capture available
			moves: NewGameMoves(
				Moves{{{2, 5}, {3, 6}}}, // simple move available
				Moves{{{2, 5}, {4, 3}}}, // capture move available
			),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.game.Moves(context.TODO(), tt.square); !cmp.Equal(got, tt.moves) {
				t.Errorf("Game.Moves(%v) = %v, want %v", tt.square, got, tt.moves)
			}
		})
	}
}
