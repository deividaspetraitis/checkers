package checkers

// NewPiece constructs and returns new instance of Piece
// with provided values
func NewPiece(player Player, k king) *Piece {
	return &Piece{
		Player: player,
		King:   k,
	}
}

// king type represents whether the piece is a king or not
type king bool

const (
	// NotKing represents a non-king piece
	NotKing king = false
	// IsKing represents a king piece
	IsKing king = true
)

// Index is helper method for computing an int value for the King type
// where 0 represents non-king piece and 1 represents king piece
func (k king) Index() int {
	if k {
		return 1
	}
	return 0
}

// Piece represents players Piece on the board Values are immutable, for any changes
// a new instance should be constructed
type Piece struct {
	Player Player
	King   king
}

// String returns string representation of the Piece
func (p *Piece) String() string {
	return p.Player.String() + func() string {
		if p.King {
			return "_king"
		}
		return ""
	}()
}

// Clone creates a new instance of Piece with the same values as the original
func (p *Piece) Clone() *Piece {
	return &Piece{
		Player: p.Player,
		King:   p.King,
	}
}
