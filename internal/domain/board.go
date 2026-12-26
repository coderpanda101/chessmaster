package domain

import (
	"errors"
	"fmt"
)

var ErrInvalidSquare = errors.New("invalid square")

type Board [64]Piece

func NewBoard() Board {
	var board Board
	backRank := [...]PieceType{Rook, Knight, Bishop, Queen, King, Bishop, Knight, Rook}
	for file, kind := range backRank {
		board[SquareAt(file, 0)] = Piece{Color: White, Type: kind}
		board[SquareAt(file, 1)] = Piece{Color: White, Type: Pawn}
		board[SquareAt(file, 6)] = Piece{Color: Black, Type: Pawn}
		board[SquareAt(file, 7)] = Piece{Color: Black, Type: kind}
	}
	return board
}

type Square int

const NoSquare Square = -1

func SquareAt(file, rank int) Square {
	if file < 0 || file >= 8 || rank < 0 || rank >= 8 {
		return NoSquare
	}
	return Square(rank*8 + file)
}

func ParseSquare(text string) (Square, error) {
	if len(text) != 2 || text[0] < 'a' || text[0] > 'h' || text[1] < '1' || text[1] > '8' {
		return NoSquare, fmt.Errorf("%w: %q (expected a1 through h8)", ErrInvalidSquare, text)
	}
	return SquareAt(int(text[0]-'a'), int(text[1]-'1')), nil
}

func (s Square) IsValid() bool { return s >= 0 && s < 64 }
func (s Square) File() int     { return int(s) % 8 }
func (s Square) Rank() int     { return int(s) / 8 }

func (s Square) String() string {
	if !s.IsValid() {
		return "-"
	}
	return string([]byte{'a' + byte(s.File()), '1' + byte(s.Rank())})
}
