package domain

import (
	"errors"
	"fmt"
	"strings"
)

var ErrInvalidMoveFormat = errors.New("expected a move like e2e4 or a7a8q")

type Move struct {
	From      Square
	To        Square
	Promotion PieceType
}

func ParseMove(text string) (Move, error) {
	text = strings.ToLower(strings.TrimSpace(text))
	if len(text) != 4 && len(text) != 5 {
		return Move{}, ErrInvalidMoveFormat
	}
	from, err := ParseSquare(text[:2])
	if err != nil {
		return Move{}, err
	}
	to, err := ParseSquare(text[2:4])
	if err != nil {
		return Move{}, err
	}
	move := Move{From: from, To: to}
	if len(text) == 5 {
		switch text[4] {
		case 'q':
			move.Promotion = Queen
		case 'r':
			move.Promotion = Rook
		case 'b':
			move.Promotion = Bishop
		case 'n':
			move.Promotion = Knight
		default:
			return Move{}, fmt.Errorf("%w: promotion must be q, r, b, or n", ErrInvalidMoveFormat)
		}
	}
	return move, nil
}

func (m Move) String() string {
	text := m.From.String() + m.To.String()
	switch m.Promotion {
	case Queen:
		return text + "q"
	case Rook:
		return text + "r"
	case Bishop:
		return text + "b"
	case Knight:
		return text + "n"
	default:
		return text
	}
}
