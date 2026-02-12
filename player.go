package checkers

// Player type represents player in the game
type Player int8

// List of available player types
const (
	RedPlayer Player = iota
	BlackPlayer
)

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
