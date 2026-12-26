package terminal

import (
	"fmt"
	"strings"

	"github.com/coderpanda101/chessmaster/internal/domain"
)

func renderBoard(state domain.GameState) string {
	var board strings.Builder
	for rank := 7; rank >= 0; rank-- {
		fmt.Fprintf(&board, "%d ", rank+1)
		for file := 0; file < 8; file++ {
			board.WriteByte(' ')
			board.WriteByte(pieceSymbol(state.Position.Board[domain.SquareAt(file, rank)]))
		}
		board.WriteByte('\n')
	}
	board.WriteString("\n   a b c d e f g h\n\n")
	switch state.Outcome.Status {
	case domain.Active:
		fmt.Fprintf(&board, "Current player: %s\nStatus: Active", state.Position.Turn)
		if state.Outcome.InCheck {
			board.WriteString(" (check)")
		}
		board.WriteByte('\n')
	case domain.Checkmate:
		fmt.Fprintf(&board, "Status: Checkmate. %s wins.\n", state.Outcome.Winner)
	case domain.Stalemate:
		board.WriteString("Status: Stalemate. Draw.\n")
	case domain.Draw:
		fmt.Fprintf(&board, "Status: Draw (%s).\n", state.Outcome.DrawReason)
	case domain.Resigned:
		fmt.Fprintf(&board, "Status: Resigned. %s wins.\n", state.Outcome.Winner)
	}
	return board.String()
}

func pieceSymbol(piece domain.Piece) byte {
	var symbol byte
	switch piece.Type {
	case domain.King:
		symbol = 'K'
	case domain.Queen:
		symbol = 'Q'
	case domain.Rook:
		symbol = 'R'
	case domain.Bishop:
		symbol = 'B'
	case domain.Knight:
		symbol = 'N'
	case domain.Pawn:
		symbol = 'P'
	default:
		return '.'
	}
	if piece.Color == domain.Black {
		return symbol + ('a' - 'A')
	}
	return symbol
}
