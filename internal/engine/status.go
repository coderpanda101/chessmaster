package engine

import (
	"iter"
	"slices"

	"github.com/coderpanda101/chessmaster/internal/domain"
)

func LegalMoves(position domain.Position, from domain.Square) []domain.Move {
	return slices.Collect(movesFrom(position, from))
}

func movesFrom(position domain.Position, from domain.Square) iter.Seq[domain.Move] {
	return func(yield func(domain.Move) bool) {
		if !from.IsValid() || position.Board[from].Color != position.Turn {
			return
		}
		piece := position.Board[from]
		for to := range position.Board {
			move := domain.Move{From: from, To: domain.Square(to)}
			if piece.Type == domain.Pawn && isPromotionRank(move.To.Rank(), piece.Color) {
				for _, promotion := range [...]domain.PieceType{domain.Queen, domain.Rook, domain.Bishop, domain.Knight} {
					move.Promotion = promotion
					if _, err := ApplyMove(position, move); err == nil && !yield(move) {
						return
					}
				}
			} else if _, err := ApplyMove(position, move); err == nil && !yield(move) {
				return
			}
		}
	}
}

func hasLegalMove(position domain.Position) bool {
	for from := range position.Board {
		for range movesFrom(position, domain.Square(from)) {
			return true
		}
	}
	return false
}

func Evaluate(position domain.Position, repetitions int) (domain.Outcome, error) {
	check, err := kingInCheck(&position.Board, position.Turn)
	if err != nil {
		return domain.Outcome{}, err
	}
	outcome := domain.Outcome{Status: domain.Active, InCheck: check}
	switch {
	case !hasLegalMove(position):
		if check {
			outcome.Status = domain.Checkmate
			outcome.Winner = position.Turn.Opponent()
		} else {
			outcome.Status = domain.Stalemate
		}
	case insufficientMaterial(&position.Board):
		outcome.Status, outcome.DrawReason = domain.Draw, domain.InsufficientMaterial
	case repetitions >= 5:
		outcome.Status, outcome.DrawReason = domain.Draw, domain.FivefoldRepetition
	case position.HalfmoveClock >= 150:
		outcome.Status, outcome.DrawReason = domain.Draw, domain.SeventyFiveMoveRule
	}
	return outcome, nil
}

func ClaimableDraw(position domain.Position, repetitions int) domain.DrawReason {
	switch {
	case repetitions >= 3:
		return domain.ThreefoldRepetition
	case position.HalfmoveClock >= 100:
		return domain.FiftyMoveRule
	default:
		return ""
	}
}

// RepetitionKey keeps only position details that can affect the available moves.
func RepetitionKey(position domain.Position) domain.Position {
	position.HalfmoveClock, position.Fullmove = 0, 0
	if position.EnPassant.IsValid() {
		rank := position.EnPassant.Rank() - pawnDirection(position.Turn)
		for _, fileDelta := range [...]int{-1, 1} {
			from := domain.SquareAt(position.EnPassant.File()+fileDelta, rank)
			if !from.IsValid() || position.Board[from] != (domain.Piece{Color: position.Turn, Type: domain.Pawn}) {
				continue
			}
			if _, err := ApplyMove(position, domain.Move{From: from, To: position.EnPassant}); err == nil {
				return position
			}
		}
	}
	position.EnPassant = domain.NoSquare
	return position
}

func insufficientMaterial(board *domain.Board) bool {
	knights, bishopSquareColor := 0, -1
	for square, piece := range board {
		switch piece.Type {
		case domain.NoPiece, domain.King:
		case domain.Knight:
			knights++
		case domain.Bishop:
			s := domain.Square(square)
			color := (s.File() + s.Rank()) % 2
			if bishopSquareColor != -1 && bishopSquareColor != color {
				return false
			}
			bishopSquareColor = color
		default:
			return false
		}
	}
	return knights == 0 || knights == 1 && bishopSquareColor == -1
}
