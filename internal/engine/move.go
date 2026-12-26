package engine

import (
	"errors"
	"fmt"

	"github.com/coderpanda101/chessmaster/internal/domain"
)

var (
	ErrNoPiece             = errors.New("there is no piece on the source square")
	ErrWrongTurn           = errors.New("that piece belongs to the other player")
	ErrOwnPiece            = errors.New("the destination contains your own piece")
	ErrKingCapture         = errors.New("a king cannot be captured")
	ErrInvalidMove         = errors.New("that piece cannot move there")
	ErrBlockedPath         = errors.New("another piece blocks the path")
	ErrKingInCheck         = errors.New("that move leaves your king in check")
	ErrPromotionRequired   = errors.New("choose a promotion piece: q, r, b, or n")
	ErrUnexpectedPromotion = errors.New("only a pawn reaching its last rank can promote")
)

// ApplyMove returns the original position on failure and a new position on success.
func ApplyMove(position domain.Position, move domain.Move) (domain.Position, error) {
	if !move.From.IsValid() || !move.To.IsValid() {
		return position, domain.ErrInvalidSquare
	}
	if move.From == move.To {
		return position, ErrInvalidMove
	}

	piece, target := position.Board[move.From], position.Board[move.To]
	switch {
	case piece.Type == domain.NoPiece:
		return position, ErrNoPiece
	case piece.Color != position.Turn:
		return position, ErrWrongTurn
	case target.Color == piece.Color:
		return position, ErrOwnPiece
	case target.Type == domain.King:
		return position, ErrKingCapture
	}

	castle := piece.Type == domain.King && abs(move.To.File()-move.From.File()) == 2
	var err error
	switch {
	case castle:
		err = validateCastle(&position, move, piece.Color)
	case piece.Type == domain.Pawn:
		err = validatePawnMove(&position, move, piece.Color)
	default:
		err = validatePieceMove(&position.Board, move.From, move.To, piece.Type)
	}
	if err != nil {
		return position, err
	}
	if piece.Type == domain.Pawn && isPromotionRank(move.To.Rank(), piece.Color) {
		switch move.Promotion {
		case domain.Queen, domain.Rook, domain.Bishop, domain.Knight:
		default:
			return position, ErrPromotionRequired
		}
	} else if move.Promotion != domain.NoPiece {
		return position, ErrUnexpectedPromotion
	}

	next := position
	next.Board[move.From] = domain.Piece{}
	next.Board[move.To] = piece
	captured := target.Type != domain.NoPiece
	next.EnPassant = domain.NoSquare
	if piece.Type == domain.Pawn {
		if move.From.File() != move.To.File() && !captured {
			next.Board[domain.SquareAt(move.To.File(), move.From.Rank())] = domain.Piece{}
			captured = true
		}
		if abs(move.To.Rank()-move.From.Rank()) == 2 {
			next.EnPassant = domain.SquareAt(move.From.File(), move.From.Rank()+pawnDirection(piece.Color))
		}
		if move.Promotion != domain.NoPiece {
			next.Board[move.To].Type = move.Promotion
		}
	}
	if castle {
		rookFrom, rookTo := castleRookSquares(move)
		next.Board[rookTo], next.Board[rookFrom] = next.Board[rookFrom], domain.Piece{}
	}
	check, err := kingInCheck(&next.Board, piece.Color)
	if err != nil {
		return position, err
	}
	if check {
		return position, ErrKingInCheck
	}

	switch piece.Type {
	case domain.King:
		_, kingSide, queenSide := castleRights(piece.Color)
		next.Castling &^= kingSide | queenSide
	case domain.Rook:
		revokeRookRight(&next.Castling, piece.Color, move.From)
	}
	if target.Type == domain.Rook {
		revokeRookRight(&next.Castling, target.Color, move.To)
	}
	if piece.Type == domain.Pawn || captured {
		next.HalfmoveClock = 0
	} else {
		next.HalfmoveClock++
	}
	if piece.Color == domain.Black {
		next.Fullmove++
	}
	next.Turn = piece.Color.Opponent()
	return next, nil
}

func isPromotionRank(rank int, color domain.Color) bool {
	return rank == 7 && color == domain.White || rank == 0 && color == domain.Black
}

func validatePawnMove(position *domain.Position, move domain.Move, color domain.Color) error {
	direction := pawnDirection(color)
	rankDelta := move.To.Rank() - move.From.Rank()
	target := position.Board[move.To]
	if move.From.File() == move.To.File() && target.Type == domain.NoPiece {
		if rankDelta == direction {
			return nil
		}
		startRank := 1
		if color == domain.Black {
			startRank = 6
		}
		if move.From.Rank() == startRank && rankDelta == 2*direction {
			between := domain.SquareAt(move.From.File(), move.From.Rank()+direction)
			if position.Board[between].Type != domain.NoPiece {
				return ErrBlockedPath
			}
			return nil
		}
	}
	if pawnAttacks(move.From, move.To, color) {
		if target.Type != domain.NoPiece {
			return nil
		}
		if move.To == position.EnPassant {
			passed := position.Board[domain.SquareAt(move.To.File(), move.From.Rank())]
			if passed.Type == domain.Pawn && passed.Color == color.Opponent() {
				return nil
			}
		}
	}
	return ErrInvalidMove
}

func validateCastle(position *domain.Position, move domain.Move, color domain.Color) error {
	rank, kingSide, queenSide := castleRights(color)
	if move.From != domain.SquareAt(4, rank) || move.To.Rank() != rank {
		return ErrInvalidMove
	}
	required := kingSide
	if move.To.File() == 2 {
		required = queenSide
	}
	if position.Castling&required == 0 {
		return errors.New("cannot castle: castling rights have been lost")
	}
	rookFrom, transit := castleRookSquares(move)
	if position.Board[rookFrom] != (domain.Piece{Color: color, Type: domain.Rook}) {
		return errors.New("cannot castle: the rook is not on its home square")
	}
	if !clearPath(&position.Board, move.From, rookFrom) {
		return fmt.Errorf("cannot castle: %w", ErrBlockedPath)
	}
	if isAttacked(&position.Board, move.From, color.Opponent()) {
		return errors.New("cannot castle while in check")
	}
	board := position.Board
	board[transit], board[move.From] = board[move.From], domain.Piece{}
	if isAttacked(&board, transit, color.Opponent()) {
		return errors.New("cannot castle through an attacked square")
	}
	return nil
}

func castleRookSquares(move domain.Move) (from, to domain.Square) {
	rank := move.From.Rank()
	if move.To.File() == 2 {
		return domain.SquareAt(0, rank), domain.SquareAt(3, rank)
	}
	return domain.SquareAt(7, rank), domain.SquareAt(5, rank)
}

func castleRights(color domain.Color) (rank int, kingSide, queenSide domain.CastlingRights) {
	if color == domain.Black {
		return 7, domain.BlackKingSide, domain.BlackQueenSide
	}
	return 0, domain.WhiteKingSide, domain.WhiteQueenSide
}

func revokeRookRight(rights *domain.CastlingRights, color domain.Color, square domain.Square) {
	rank, kingSide, queenSide := castleRights(color)
	switch square {
	case domain.SquareAt(0, rank):
		*rights &^= queenSide
	case domain.SquareAt(7, rank):
		*rights &^= kingSide
	}
}
