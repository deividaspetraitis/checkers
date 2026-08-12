package checkers

// Player type represents player in the game
type Player int8

// List of available player types
const (
	UnknownPlayer Player = iota - 1
	RedPlayer
	BlackPlayer
)

// Opponent returns the opponent player for the given player
func (p Player) Opponent() Player {
	switch p {
	case RedPlayer:
		return BlackPlayer
	case BlackPlayer:
		return RedPlayer
	default:
		return UnknownPlayer // Invalid player
	}
}

// String returns string representation of the Player
func (p Player) String() string {
	switch p {
	case RedPlayer:
		return "R" // R for Red Player
	case BlackPlayer:
		return "B" // B for Black Player
	default:
		return "U" // U for Unknown Player
	}
}
