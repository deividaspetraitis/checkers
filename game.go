package checkers

import (
	"errors"
	"sync"
)

// GameOption represents a functional option for configuring a new game instance
type GameOption func(*Game)

// WithBoard defines a custom board for the game instance
func WithBoard(b Board) GameOption {
	return func(g *Game) {
		g.board = b
	}
}

// WithRules defines a set of rules for the game instance
func WithRules(r Rules) GameOption {
	return func(g *Game) {
		g.rules = r
	}
}

// WithStartingPlayer sets the starting player for the game instance
func WithStartingPlayer(p Player) GameOption {
	return func(g *Game) {
		g.turn = p
	}
}

// Game represents a checkers game instance
type Game struct {
	board Board        // game board
	rules Rules        // game rules
	turn  Player       // current player turn in game
	mu    sync.RWMutex // guards game state
}

// NewGame constructs a new game instance
func NewGame(opt ...GameOption) (*Game, error) {
	game := &Game{}

	// apply provided options to the game instance
	for _, o := range opt {
		o(game)
	}

	// initialize a board if not provided via options
	if game.board.GetPiecesCount() != PIECES {
		game.board = NewBoard()
	}

	if game.rules.Empty() {
		return nil, errors.New("game rules are not defined")
	}

	if game.turn.String() == "U" {
		game.turn = RedPlayer // Dark color starts
	}

	return game, nil
}

// Turn returns current player turn in the game
func (g *Game) Turn() Player {
	return g.turn
}

// Board returns current game board state
func (g *Game) Board() Board {
	return g.board
}

// Rules returns current game rules
func (g *Game) Rules() Rules {
	return g.rules
}

var ErrMove = errors.New("TODO")

// SimpleMove performs a simple move ( non-capture move ) on the game board
func (g *Game) SimpleMove(m Move) error {
	src, ok := m.Source()
	if !ok {
		return ErrMove // TODO
	}

	// retrieve available moves for the source square
	moves := g.Moves(src)
	if !moves.Simple.Contains(m) {
		return ErrMove // simple move is not available for the source square
	}

	if g.rules.Enabled(RuleCapturesMandatory) && len(moves.Capture) > 0 {
		return ErrMove // captures are mandatory
	}

	// perform the move and update the board state
	g.mu.Lock()
	defer g.mu.Unlock()
	b, err := g.board.SimpleMove(m)
	if err != nil {
		return err
	}

	g.board = b

	return nil
}

// CaptureMove performs a capture move on the game board
func (g *Game) CaptureMove(m Move) error {
	src, ok := m.Source()
	if !ok {
		return ErrMove // TODO
	}

	// retrieve available moves for the source square
	moves := g.Moves(src)
	if !moves.Capture.Contains(m) {
		return ErrMove // given move is not available
	}

	return nil
}

// GameMoves represents available move types
// for current state of the game
type GameMoves struct {
	Simple  Moves
	Capture Moves
}

// NewGameMoves constructs a new GameMoves instance with given simple and capture moves
func NewGameMoves(simple, capture Moves) GameMoves {
	return GameMoves{
		Simple:  simple,
		Capture: capture,
	}
}

// Contains reports whether GameMoves contains move m
func (gm GameMoves) Contains(m Move) bool {
	return gm.Simple.Contains(m) || gm.Capture.Contains(m)
}

// Moves returns available moves for current game state.
// When captures are enforced and are available for any square for current player
// then only capture moves are returned ( simple moves will be empty ) otherwise
// all available moves are returned for given square.
func (g *Game) Moves(s Square) GameMoves {
	// captures are not mandatory thus
	// we can return all available moves for the square
	if !g.rules.Enabled(RuleCapturesMandatory) {
		return NewGameMoves(
			squareSimpleMoves(g.board, s),
			squareCaptureMoves(g.board, s),
		)
	}

	// given that captures are mandatory retrieve all possible capture
	// moves for all player squares to enforce the rule if any capture
	// moves are available
	availableCaptures := boardCaptureMoves(g.board, g.turn)
	if len(availableCaptures) != 0 {
		return NewGameMoves(
			nil, // simple moves are not available when captures are mandatory
			availableCaptures,
		)
	}

	// no capture moves available, return simple moves for the square
	return NewGameMoves(squareSimpleMoves(g.board, s), nil)
}
