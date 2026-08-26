package checkers

import (
	"context"
	"sync"

	"github.com/deividaspetraitis/checkers/errors"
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

// WithWinner sets the winner of the game instance
func WithWinner(p Player) GameOption {
	return func(g *Game) {
		g.winner = p
	}
}

// WithStatus sets the status of the game instance
func WithStatus(status GameStatus) GameOption {
	return func(g *Game) {
		g.status = status
	}
}

// GameStatus represents the current status of the game
type GameStatus int8

const (
	// GameStatusUnknown indicates that the game is not know status state
	GameStatusUnknown GameStatus = iota
	// GameStatusInProgress indicates that the game is currently in progress
	GameStatusInProgress
	// GameStatusFinished indicates that the game has finished
	GameStatusFinished
)

// Game represents a checkers game instance
type Game struct {
	board  Board        // game board
	rules  Rules        // game rules
	turn   Player       // current player turn in game
	winner Player       // winner of the game, if any. TODO: draw condition
	status GameStatus   // current game status
	mu     sync.RWMutex // guards game state
}

// NewGame constructs a new game instance
func NewGame(opt ...GameOption) (*Game, error) {
	game := &Game{
		board:  NewBoard(),           // default board state
		turn:   RedPlayer,            // default starting player
		winner: UnknownPlayer,        // winner is not known at the start
		status: GameStatusInProgress, // default game status
	}

	// apply provided options to the game instance
	for _, o := range opt {
		o(game)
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

// Winner returns the winner of the game, if any
func (g *Game) Winner() Player {
	return g.winner
}

// Status returns current game status
func (g *Game) Status() GameStatus {
	return g.status
}

// ApplyMove attempts to apply the given move to the game board and updates the game state accordingly.
// Error is returned if the move is invalid or cannot be applied.
func (g *Game) ApplyMove(ctx context.Context, move Move) error {
	if g.status == GameStatusFinished {
		return errors.New("the game is finished, no moves can be applied")
	}

	moves, err := g.legalMoves(ctx, move)
	if err != nil {
		return errors.Wrapf(err, "the move path [ %s ] is not available", move)
	}

	switch {
	case moves.Simple.Contains(move):
		return errors.Wrapf(g.SimpleMove(ctx, move), "simple move failed")
	case moves.Capture.Contains(move):
		return errors.Wrapf(g.CaptureMove(ctx, move), "capture move failed")
	default:
		return errors.Newf("the move path [ %s ] is not available", move)
	}
}

// SimpleMove performs a simple move ( non-capture move ) on the game board
func (g *Game) SimpleMove(ctx context.Context, m Move) error {
	if g.status == GameStatusFinished {
		return errors.New("the game is finished, no moves can be applied")
	}

	moves, err := g.legalMoves(ctx, m)
	if err != nil {
		return errors.Wrapf(err, "the move path [ %s ] is not available", m)
	}

	if !moves.Simple.Contains(m) {
		return errors.Newf("the path [ %s ] is not any of available simple moves %s", m, moves.Simple)
	}

	if g.rules.Enabled(RuleCapturesMandatory) && len(moves.Capture) > 0 {
		return errors.New("when capture moves are available simple moves are not allowed")
	}

	return g.applyMove(ctx, m, g.board.SimpleMove)
}

// CaptureMove performs a capture move on the game board
func (g *Game) CaptureMove(ctx context.Context, m Move) error {
	if g.status == GameStatusFinished {
		return errors.New("the game is finished, no moves can be applied")
	}

	moves, err := g.legalMoves(ctx, m)
	if err != nil {
		return errors.Wrapf(err, "the move path [ %s ] is not available", m)
	}

	if !moves.Capture.Contains(m) {
		return errors.Newf("the path [ %s ] is not any of available capture moves %s", m, moves.Capture)
	}

	return g.applyMove(ctx, m, g.board.CaptureMove)
}

// legalMoves checks if the given move is available for the current game state.
// Returns the available moves for the source square of the move.
func (g *Game) legalMoves(ctx context.Context, move Move) (GameMoves, error) {
	src, ok := move.Source()
	if !ok {
		return GameMoves{}, errors.Newf("source square %v not found", src)
	}

	piece := g.Board().Get(ctx, src)
	if piece == nil {
		return GameMoves{}, errors.Newf("no piece found at source square %v", src)
	}

	if piece.Player != g.Turn() {
		return GameMoves{}, errors.Newf(
			"piece at source square %v belongs to player %v, but it's player %v's turn",
			src,
			piece.Player,
			g.Turn(),
		)
	}

	moves := g.Moves(ctx, src)
	if moves.Simple.IsEmpty() && moves.Capture.IsEmpty() {
		return GameMoves{}, errors.Newf("no available moves for the given source square %v", src)
	}

	return moves, nil
}

// applyMove performs actual move operation on the game board using the provided move function and updates the game state accordingly
func (g *Game) applyMove(ctx context.Context, m Move, moveFunc func(ctx context.Context, move Move) (Board, error)) error {
	// perform the move and update the board state
	g.mu.Lock()
	defer g.mu.Unlock()
	b, err := moveFunc(ctx, m)
	if err != nil {
		return err
	}

	g.board = b                              // update the board state after the move
	g.turn = g.turn.Opponent()               // switch turn to the opponent player
	g.status = g.determineGameStatus(ctx, b) // update the game status after the move
	g.winner = g.determineGameWinner(ctx, b) // update the game winner after the move

	return nil
}

// determineGameStatus checks the current game board state and determines whether the game is still in progress or has finished
// The game is considered finished if either player has no pieces left on the board or if any of the players has no available moves
// (both simple and capture).
func (g *Game) determineGameStatus(ctx context.Context, b Board) GameStatus {
	for _, player := range []Player{RedPlayer, BlackPlayer} {
		if b.playerSquares(ctx, player).IsEmpty() {
			return GameStatusFinished
		}

		if boardSimpleMoves(ctx, b, player).IsEmpty() && boardCaptureMoves(ctx, b, player).IsEmpty() {
			return GameStatusFinished
		}
	}

	return GameStatusInProgress
}

// determineGameWinner checks the current game board state and determines the winner of the game if it has finished.
func (g *Game) determineGameWinner(ctx context.Context, b Board) Player {
	if g.determineGameStatus(ctx, b) != GameStatusFinished {
		return UnknownPlayer // game is not finished, no winner yet
	}

	for _, player := range []Player{RedPlayer, BlackPlayer} {
		playerPieces := b.playerSquares(ctx, player)
		if playerPieces.IsEmpty() {
			return player.Opponent() // player has no pieces left, opponent wins
		}

		if boardSimpleMoves(ctx, b, player).IsEmpty() && boardCaptureMoves(ctx, b, player).IsEmpty() {
			return player.Opponent() // player has no available legal moves left, opponent wins
		}
	}

	return UnknownPlayer // both players have pieces left, must be a draw or stalemate (not handled in this implementation)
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
func (g *Game) Moves(ctx context.Context, s Square) GameMoves {
	// captures are not mandatory thus
	// we can return all available moves for the square
	if !g.rules.Enabled(RuleCapturesMandatory) {
		return NewGameMoves(
			squareSimpleMoves(ctx, g.board, s),
			squareCaptureMoves(ctx, g.board, s),
		)
	}

	// given that captures are mandatory retrieve all possible capture
	// moves for all player squares to enforce the rule if any capture
	// moves are available
	availableCaptures := boardCaptureMoves(ctx, g.board, g.turn)
	if len(availableCaptures) != 0 {
		return NewGameMoves(
			nil, // simple moves are not available when captures are mandatory
			availableCaptures,
		)
	}

	// no capture moves available, return simple moves for the square
	return NewGameMoves(squareSimpleMoves(ctx, g.board, s), nil)
}
