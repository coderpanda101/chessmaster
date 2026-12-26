package engine

import (
	"fmt"

	"github.com/coderpanda101/chessmaster/internal/domain"
)

func kingInCheck(board *domain.Board, color domain.Color) (bool, error) {
	for square, piece := range board {
		if piece.Color == color && piece.Type == domain.King {
			return isAttacked(board, domain.Square(square), color.Opponent()), nil
		}
	}
	return false, fmt.Errorf("invalid position: no %s king", color)
}

func isAttacked(board *domain.Board, target domain.Square, by domain.Color) bool {
	for square, piece := range board {
		if piece.Color != by || piece.Type == domain.NoPiece {
			continue
		}
		from := domain.Square(square)
		if piece.Type == domain.Pawn {
			if pawnAttacks(from, target, by) {
				return true
			}
		} else if validatePieceMove(board, from, target, piece.Type) == nil {
			return true
		}
	}
	return false
}

func pawnAttacks(from, to domain.Square, color domain.Color) bool {
	return abs(to.File()-from.File()) == 1 && to.Rank()-from.Rank() == pawnDirection(color)
}

func pawnDirection(color domain.Color) int {
	if color == domain.Black {
		return -1
	}
	return 1
}

func validatePieceMove(board *domain.Board, from, to domain.Square, kind domain.PieceType) error {
	if from == to {
		return ErrInvalidMove
	}
	files, ranks := abs(to.File()-from.File()), abs(to.Rank()-from.Rank())
	straight, diagonal := files == 0 || ranks == 0, files == ranks
	switch kind {
	case domain.Knight:
		if files*ranks == 2 {
			return nil
		}
		return ErrInvalidMove
	case domain.King:
		if files <= 1 && ranks <= 1 {
			return nil
		}
		return ErrInvalidMove
	case domain.Rook:
		if !straight {
			return ErrInvalidMove
		}
	case domain.Bishop:
		if !diagonal {
			return ErrInvalidMove
		}
	case domain.Queen:
		if !straight && !diagonal {
			return ErrInvalidMove
		}
	default:
		return ErrInvalidMove
	}
	if !clearPath(board, from, to) {
		return ErrBlockedPath
	}
	return nil
}

func clearPath(board *domain.Board, from, to domain.Square) bool {
	fileStep, rankStep := sign(to.File()-from.File()), sign(to.Rank()-from.Rank())
	for file, rank := from.File()+fileStep, from.Rank()+rankStep; file != to.File() || rank != to.Rank(); file, rank = file+fileStep, rank+rankStep {
		if board[domain.SquareAt(file, rank)].Type != domain.NoPiece {
			return false
		}
	}
	return true
}

func abs(n int) int {
	if n < 0 {
		return -n
	}
	return n
}

func sign(n int) int {
	switch {
	case n < 0:
		return -1
	case n > 0:
		return 1
	default:
		return 0
	}
}
