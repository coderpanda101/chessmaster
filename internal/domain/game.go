package domain

type CastlingRights uint8

const (
	WhiteKingSide CastlingRights = 1 << iota
	WhiteQueenSide
	BlackKingSide
	BlackQueenSide
)

type Position struct {
	Board         Board
	Turn          Color
	Castling      CastlingRights
	EnPassant     Square
	HalfmoveClock int
	Fullmove      int
}

func NewPosition() Position {
	return Position{
		Board:     NewBoard(),
		Turn:      White,
		Castling:  WhiteKingSide | WhiteQueenSide | BlackKingSide | BlackQueenSide,
		EnPassant: NoSquare,
		Fullmove:  1,
	}
}

type Status string

const (
	Active    Status = "active"
	Checkmate Status = "checkmate"
	Stalemate Status = "stalemate"
	Draw      Status = "draw"
	Resigned  Status = "resigned"
)

type DrawReason string

const (
	InsufficientMaterial DrawReason = "insufficient mating material"
	ThreefoldRepetition  DrawReason = "threefold repetition"
	FivefoldRepetition   DrawReason = "fivefold repetition"
	FiftyMoveRule        DrawReason = "50-move rule"
	SeventyFiveMoveRule  DrawReason = "75-move rule"
)

type Outcome struct {
	Status     Status
	InCheck    bool
	Winner     Color
	DrawReason DrawReason
}

type GameState struct {
	Position Position
	Outcome  Outcome
	History  []Move
}
