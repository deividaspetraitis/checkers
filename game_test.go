package checkers

import (
	"context"
	"testing"

	"github.com/google/go-cmp/cmp"
)

func TestGameSimpleMove(t *testing.T) {
	tests := []struct {
		name   string
		game   *Game
		move   Move
		winner Player
		status GameStatus
		error  bool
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
			move:   Move{{5, 2}, {4, 1}},
			winner: UnknownPlayer,
			status: GameStatusInProgress,
			error:  false,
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
			move:   Move{{3, 0}, {4, 1}},
			winner: UnknownPlayer,
			status: GameStatusInProgress,
			error:  false,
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
					winner: BlackPlayer,
					turn:   RedPlayer, // Red color starts
				}
			}(),
			move:   Move{{2, 1}, {3, 0}},
			winner: BlackPlayer,
			status: GameStatusFinished,
			error:  true,
		},
		{
			//   |---|---|---|---|---|---|---|---|
			// 0 |   | R |   | W |   | W |   | W |
			//   |---|---|---|---|---|---|---|---|
			// 1 | W |   | W |   | W |   | W |   |
			//   |---|---|---|---|---|---|---|---|
			// 2 |   | W |   | W |   | W |   | W |
			//   |---|---|---|---|---|---|---|---|
			// 3 |   |   |   |   |   |   |   |   |
			//   |---|---|---|---|---|---|---|---|
			// 4 |   |   |   |   |   |   |   | B |
			//   |---|---|---|---|---|---|---|---|
			// 5 |   |   |   |   |   |   |   |   |
			//   |---|---|---|---|---|---|---|---|
			// 6 |   |   |   |   |   |   |   |   |
			//   |---|---|---|---|---|---|---|---|
			// 7 |   |   |   |   |   |   |   |   |
			//   |---|---|---|---|---|---|---|---|
			//     0   1   2   3   4   5   6   7
			name: "Game is finished when black player has no moves left",
			game: func() *Game {
				board := NewBoard()
				board[5][0], board[5][2], board[5][4], board[5][6] = nil, nil, nil, nil // remove all black pieces
				board[6][1], board[6][3], board[6][5], board[6][7] = nil, nil, nil, nil // remove all black pieces
				board[7][0], board[7][2], board[7][4], board[7][6] = nil, nil, nil, nil // remove all black pieces

				return &Game{
					board: board,
					turn:  RedPlayer, // makes no difference in the result if it's red or black turn, but let's say it's red's turn
				}
			}(),
			move:   Move{{2, 7}, {3, 6}}, // move red to (3,6) to block black's move
			winner: RedPlayer,
			status: GameStatusFinished,
			error:  false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.game.SimpleMove(context.TODO(), tt.move)
			if (err != nil) != tt.error {
				t.Errorf("Game.SimpleMove(%v) error = %v, want error: %v", tt.move, err, tt.error)
			}

			if tt.winner != tt.game.Winner() {
				t.Errorf("Game.Capture(%v) winner = %v, want winner: %v", tt.move, tt.game.Winner(), tt.winner)
			}

			if tt.status != tt.game.Status() {
				t.Errorf("Game.SimpleMove(%v) status = %v, want status: %v", tt.move, tt.game.Status(), tt.status)
			}
		})
	}
}

func TestGameCaptureMove(t *testing.T) {
	tests := []struct {
		name   string
		game   *Game
		move   Move
		winner Player
		status GameStatus
		error  bool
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
			move:   Move{{5, 4}, {3, 6}},
			winner: UnknownPlayer,
			status: GameStatusInProgress,
			error:  false,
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
			move:   Move{{5, 4}, {3, 6}},
			status: GameStatusFinished,
			error:  true,
		},
		{
			//   |---|---|---|---|---|---|---|---|
			// 0 |   | R |   | W |   | W |   | W |
			//   |---|---|---|---|---|---|---|---|
			// 1 | W |   | W |   | W |   | W |   |
			//   |---|---|---|---|---|---|---|---|
			// 2 |   | W |   | W |   | W |   | W |
			//   |---|---|---|---|---|---|---|---|
			// 3 |   |   |   |   |   |   | B |   |
			//   |---|---|---|---|---|---|---|---|
			// 4 |   |   |   |   |   |   |   |   |
			//   |---|---|---|---|---|---|---|---|
			// 5 |   |   |   |   |   |   |   |   |
			//   |---|---|---|---|---|---|---|---|
			// 6 |   |   |   |   |   |   |   |   |
			//   |---|---|---|---|---|---|---|---|
			// 7 |   |   |   |   |   |   |   |   |
			//   |---|---|---|---|---|---|---|---|
			//     0   1   2   3   4   5   6   7
			name: "Game is finished when black player has no moves left",
			game: func() *Game {
				board := NewBoard()
				board[5][0], board[5][2], board[5][4], board[5][6] = nil, nil, nil, nil // remove all black pieces
				board[6][1], board[6][3], board[6][5], board[6][7] = nil, nil, nil, nil // remove all black pieces
				board[7][0], board[7][2], board[7][4], board[7][6] = nil, nil, nil, nil // remove all black pieces

				board[3][6] = NewPiece(BlackPlayer, NotKing) // add a black piece to be captured by red player

				return &Game{
					board: board,
					turn:  RedPlayer, // makes no difference in the result if it's red or black turn, but let's say it's red's turn
				}
			}(),
			move:   Move{{2, 5}, {4, 7}}, // capture black piece at (3,6)
			winner: RedPlayer,
			status: GameStatusFinished,
			error:  false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.game.CaptureMove(context.TODO(), tt.move)
			if (err != nil) != tt.error {
				t.Errorf("Game.Capture(%v) error = %v, want error: %v", tt.move, err, tt.error)
			}

			if tt.winner != tt.game.Winner() {
				t.Errorf("Game.Capture(%v) winner = %v, want winner: %v", tt.move, tt.game.Winner(), tt.winner)
			}

			if tt.status != tt.game.Status() {
				t.Errorf("Game.SimpleMove(%v) status = %v, want status: %v", tt.move, tt.game.Status(), tt.status)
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
					board:  board,
					rules:  rules,
					turn:   RedPlayer, // Red color starts
					status: GameStatusInProgress,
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

func TestDetermineGameStatus(t *testing.T) {
	tests := []struct {
		name   string
		game   *Game
		status GameStatus
	}{
		{
			//   |---|---|---|---|---|---|---|---|
			// 0 |   |   |   |   |   |   |   |   |
			//   |---|---|---|---|---|---|---|---|
			// 1 |   |   |   |   |   |   |   |   |
			//   |---|---|---|---|---|---|---|---|
			// 2 |   |   |   |   |   |   |   |   |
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
			name: "Game is finished when red player has no pieces left",
			game: func() *Game {
				board := NewBoard()
				board[0][1], board[0][3], board[0][5], board[0][7] = nil, nil, nil, nil // remove all red pieces
				board[1][0], board[1][2], board[1][4], board[1][6] = nil, nil, nil, nil // remove all red pieces
				board[2][1], board[2][3], board[2][5], board[2][7] = nil, nil, nil, nil // remove all red pieces
				return &Game{
					board: board,
					turn:  RedPlayer,
				}
			}(),
			status: GameStatusFinished,
		},
		{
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
			// 5 |   |   |   |   |   |   |   |   |
			//   |---|---|---|---|---|---|---|---|
			// 6 |   |   |   |   |   |   |   |   |
			//   |---|---|---|---|---|---|---|---|
			// 7 |   |   |   |   |   |   |   |   |
			//   |---|---|---|---|---|---|---|---|
			//     0   1   2   3   4   5   6   7
			name: "Game is finished when black player has no pieces left",
			game: func() *Game {
				board := NewBoard()
				board[5][0], board[5][2], board[5][4], board[5][6] = nil, nil, nil, nil // remove all black pieces
				board[6][1], board[6][3], board[6][5], board[6][7] = nil, nil, nil, nil // remove all black pieces
				board[7][0], board[7][2], board[7][4], board[7][6] = nil, nil, nil, nil // remove all black pieces
				return &Game{
					board: board,
					turn:  BlackPlayer,
				}
			}(),
			status: GameStatusFinished,
		},
		{
			//   |---|---|---|---|---|---|---|---|
			// 0 |   | R |   | W |   | W |   | W |
			//   |---|---|---|---|---|---|---|---|
			// 1 | W |   | W |   | W |   | W |   |
			//   |---|---|---|---|---|---|---|---|
			// 2 |   | W |   | W |   | W |   |   |
			//   |---|---|---|---|---|---|---|---|
			// 3 |   |   |   |   |   |   | W |   |
			//   |---|---|---|---|---|---|---|---|
			// 4 |   |   |   |   |   |   |   | B |
			//   |---|---|---|---|---|---|---|---|
			// 5 |   |   |   |   |   |   |   |   |
			//   |---|---|---|---|---|---|---|---|
			// 6 |   |   |   |   |   |   |   |   |
			//   |---|---|---|---|---|---|---|---|
			// 7 |   |   |   |   |   |   |   |   |
			//   |---|---|---|---|---|---|---|---|
			//     0   1   2   3   4   5   6   7
			name: "Game is finished when black player has no moves left",
			game: func() *Game {
				board := NewBoard()
				board[5][0], board[5][2], board[5][4], board[5][6] = nil, nil, nil, nil // remove all black pieces
				board[6][1], board[6][3], board[6][5], board[6][7] = nil, nil, nil, nil // remove all black pieces
				board[7][0], board[7][2], board[7][4], board[7][6] = nil, nil, nil, nil // remove all black pieces

				board[2][7], board[3][6] = nil, board[2][7] // move red to (3,6) to block black's move

				return &Game{
					board: board,
					turn:  RedPlayer, // makes no difference in the result if it's red or black turn, but let's say it's red's turn
				}
			}(),
			status: GameStatusFinished,
		},
		{
			name: "Game is not finished when both players have pieces and moves left",
			game: func() *Game {
				return &Game{
					board: NewBoard(),
				}
			}(),
			status: GameStatusInProgress,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.game.determineGameStatus(context.TODO(), tt.game.board); got != tt.status {
				t.Errorf("Game.determineGameStatus() = %v, want %v", got, tt.status)
			}
		})
	}
}

func TestDetermineGameWinner(t *testing.T) {
	tests := []struct {
		name   string
		game   *Game
		winner Player
	}{
		{
			//   |---|---|---|---|---|---|---|---|
			// 0 |   |   |   |   |   |   |   |   |
			//   |---|---|---|---|---|---|---|---|
			// 1 |   |   |   |   |   |   |   |   |
			//   |---|---|---|---|---|---|---|---|
			// 2 |   |   |   |   |   |   |   |   |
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
			name: "Red player has no pieces left, black player wins",
			game: func() *Game {
				board := NewBoard()
				board[0][1], board[0][3], board[0][5], board[0][7] = nil, nil, nil, nil // remove all red pieces
				board[1][0], board[1][2], board[1][4], board[1][6] = nil, nil, nil, nil // remove all red pieces
				board[2][1], board[2][3], board[2][5], board[2][7] = nil, nil, nil, nil // remove all red pieces
				return &Game{
					board: board,
					turn:  RedPlayer,
				}
			}(),
			winner: BlackPlayer,
		},
		{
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
			// 5 |   |   |   |   |   |   |   |   |
			//   |---|---|---|---|---|---|---|---|
			// 6 |   |   |   |   |   |   |   |   |
			//   |---|---|---|---|---|---|---|---|
			// 7 |   |   |   |   |   |   |   |   |
			//   |---|---|---|---|---|---|---|---|
			//     0   1   2   3   4   5   6   7
			name: "Black player has no pieces left, red player wins",
			game: func() *Game {
				board := NewBoard()
				board[5][0], board[5][2], board[5][4], board[5][6] = nil, nil, nil, nil // remove all black pieces
				board[6][1], board[6][3], board[6][5], board[6][7] = nil, nil, nil, nil // remove all black pieces
				board[7][0], board[7][2], board[7][4], board[7][6] = nil, nil, nil, nil // remove all black pieces
				return &Game{
					board: board,
					turn:  BlackPlayer,
				}
			}(),
			winner: RedPlayer,
		},
		{
			//   |---|---|---|---|---|---|---|---|
			// 0 |   | R |   | W |   | W |   | W |
			//   |---|---|---|---|---|---|---|---|
			// 1 | W |   | W |   | W |   | W |   |
			//   |---|---|---|---|---|---|---|---|
			// 2 |   | W |   | W |   | W |   |   |
			//   |---|---|---|---|---|---|---|---|
			// 3 |   |   |   |   |   |   | W |   |
			//   |---|---|---|---|---|---|---|---|
			// 4 |   |   |   |   |   |   |   | B |
			//   |---|---|---|---|---|---|---|---|
			// 5 |   |   |   |   |   |   |   |   |
			//   |---|---|---|---|---|---|---|---|
			// 6 |   |   |   |   |   |   |   |   |
			//   |---|---|---|---|---|---|---|---|
			// 7 |   |   |   |   |   |   |   |   |
			//   |---|---|---|---|---|---|---|---|
			//     0   1   2   3   4   5   6   7
			name: "Black player has no legal moves left, red player wins",
			game: func() *Game {
				board := NewBoard()
				board[5][0], board[5][2], board[5][4], board[5][6] = nil, nil, nil, nil // remove all black pieces
				board[6][1], board[6][3], board[6][5], board[6][7] = nil, nil, nil, nil // remove all black pieces
				board[7][0], board[7][2], board[7][4], board[7][6] = nil, nil, nil, nil // remove all black pieces

				board[2][7], board[3][6] = nil, board[2][7] // move red to (3,6) to block black's move

				return &Game{
					board: board,
					turn:  RedPlayer, // makes no difference in the result if it's red or black turn, but let's say it's red's turn
				}
			}(),
			winner: RedPlayer,
		},
		{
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
			name: "The winner is not clear ( draw ) when both players has pieces but no available moves left",
			game: func() *Game {
				return &Game{
					board: NewBoard(),
				}
			}(),
			winner: UnknownPlayer,
		},
		{
			name: "The winner is not clear when both players has pieces and available moves left",
			game: func() *Game {
				return &Game{
					board: NewBoard(),
				}
			}(),
			winner: UnknownPlayer,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.game.determineGameWinner(context.TODO(), tt.game.board); got != tt.winner {
				t.Errorf("Game.determineGameWinner() = %v, want %v", got, tt.winner)
			}
		})
	}
}
