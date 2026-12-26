package engine

import (
	"errors"
	"slices"
	"strings"
	"testing"

	"github.com/coderpanda101/chessmaster/internal/domain"
)

const allCastling = domain.WhiteKingSide | domain.WhiteQueenSide | domain.BlackKingSide | domain.BlackQueenSide

func TestPerftReferencePositions(t *testing.T) {
	kiwipete := testPosition(t, domain.White, "r3k2r/p1ppqpb1/bn2pnp1/3PN3/1p2P3/2N2Q1p/PPPBBPPP/R3K2R")
	kiwipete.Castling = allCastling
	for _, test := range []struct {
		name     string
		position domain.Position
		counts   []int
	}{
		{"starting position", domain.NewPosition(), []int{20, 400, 8902, 197281}},
		{"Kiwipete", kiwipete, []int{48, 2039, 97862}},
	} {
		t.Run(test.name, func(t *testing.T) {
			for i, want := range test.counts {
				if got := perft(t, test.position, i+1); got != want {
					t.Fatalf("depth %d: got %d legal move sequences, want %d", i+1, got, want)
				}
			}
		})
	}
}

func TestRejectingMovePreservesPosition(t *testing.T) {
	standard := domain.NewPosition()
	pinned := testPosition(t, domain.White, "4r1k1/8/8/8/8/8/4R3/4K3")
	edge := testPosition(t, domain.White, "4k3/8/8/8/4P3/R7/8/4K3")
	pawnAttack := testPosition(t, domain.White, "4k3/8/8/8/8/4p3/8/4K3")
	for _, test := range []struct {
		position domain.Position
		move     string
		want     error
	}{
		{standard, "e7e5", ErrWrongTurn},
		{standard, "e3e4", ErrNoPiece},
		{standard, "b1d2", ErrOwnPiece},
		{standard, "a1a3", ErrBlockedPath},
		{standard, "e2d3", ErrInvalidMove},
		{standard, "e2e4q", ErrUnexpectedPromotion},
		{edge, "a3h2", ErrInvalidMove},
		{edge, "e4e3", ErrInvalidMove},
		{pinned, "e2f2", ErrKingInCheck},
		{pawnAttack, "e1d2", ErrKingInCheck},
	} {
		t.Run(test.move, func(t *testing.T) {
			got, err := ApplyMove(test.position, testMove(t, test.move))
			if !errors.Is(err, test.want) || got != test.position {
				t.Fatalf("got error %v and changed position = %t; want %v and unchanged position", err, got != test.position, test.want)
			}
		})
	}
	play(t, pawnAttack, "e1e2") // A pawn does not attack straight ahead.
}

func TestCastlingPathAndAttacks(t *testing.T) {
	for _, test := range []struct {
		name, placement, move string
		wantError             bool
	}{
		{"rook and b-file may be attacked", "rr2k3/8/8/8/8/8/8/R3K2R", "e1c1", false},
		{"queenside b-file is blocked", "4k3/8/8/8/8/8/8/RN2K3", "e1c1", true},
		{"king starts in check", "k3r3/8/8/8/8/8/8/4K2R", "e1g1", true},
		{"king crosses check", "k4r2/8/8/8/8/8/8/4K2R", "e1g1", true},
		{"king lands in check", "k5r1/8/8/8/8/8/8/4K2R", "e1g1", true},
	} {
		t.Run(test.name, func(t *testing.T) {
			position := testPosition(t, domain.White, test.placement)
			position.Castling = domain.WhiteKingSide | domain.WhiteQueenSide
			next, err := ApplyMove(position, testMove(t, test.move))
			if (err != nil) != test.wantError {
				t.Fatalf("castling returned %v; want error = %t", err, test.wantError)
			}
			if err == nil {
				king := next.Board[domain.SquareAt(2, 0)]
				rook := next.Board[domain.SquareAt(3, 0)]
				if king.Type != domain.King || rook.Type != domain.Rook || next.Board[0].Type != domain.NoPiece || next.Castling != 0 {
					t.Fatalf("castling did not relocate both pieces and remove both rights")
				}
			}
		})
	}

	position := testPosition(t, domain.White, "r3k2r/8/8/8/8/8/8/R3K2R")
	position.Castling = allCastling
	next := play(t, position, "a1a8")
	if want := domain.WhiteKingSide | domain.BlackKingSide; next.Castling != want {
		t.Errorf("rook capture left rights %b, want %b", next.Castling, want)
	}
	position = play(t, position, "h1h2")
	position = play(t, position, "h8h7")
	position = play(t, position, "h2h1")
	position = play(t, position, "h7h8")
	if _, err := ApplyMove(position, testMove(t, "e1g1")); err == nil {
		t.Fatal("castling was allowed after the rook returned to its home square")
	}
}

func TestEnPassantAndRepetitionKey(t *testing.T) {
	position := testPosition(t, domain.Black, "4k3/3p4/8/4P3/8/8/8/4K3")
	position = play(t, position, "d7d5")
	withoutTarget := position
	withoutTarget.EnPassant = domain.NoSquare
	if RepetitionKey(position) == RepetitionKey(withoutTarget) {
		t.Fatal("a legal en passant capture must distinguish repetition keys")
	}
	next := play(t, position, "e5d6")
	if next.Board[domain.SquareAt(3, 4)].Type != domain.NoPiece ||
		next.Board[domain.SquareAt(3, 5)] != (domain.Piece{Color: domain.White, Type: domain.Pawn}) ||
		next.HalfmoveClock != 0 || next.EnPassant != domain.NoSquare {
		t.Fatal("en passant did not move the capturer, clear the passed pawn, and reset the clocks/target")
	}
	expired := play(t, play(t, position, "e1f1"), "e8f8")
	if _, err := ApplyMove(expired, testMove(t, "e5d6")); !errors.Is(err, ErrInvalidMove) {
		t.Fatalf("expired en passant got error %v, want %v", err, ErrInvalidMove)
	}

	pinned := testPosition(t, domain.Black, "k3r3/3p4/8/4P3/8/8/8/4K3")
	pinned = play(t, pinned, "d7d5")
	if _, err := ApplyMove(pinned, testMove(t, "e5d6")); !errors.Is(err, ErrKingInCheck) {
		t.Fatalf("pinned en passant got error %v, want %v", err, ErrKingInCheck)
	}
	key := pinned
	key.EnPassant, key.HalfmoveClock, key.Fullmove = domain.NoSquare, 0, 0
	if RepetitionKey(pinned) != key {
		t.Fatal("an unusable en passant target and clocks must not distinguish repetition keys")
	}
}

func TestPromotion(t *testing.T) {
	position := testPosition(t, domain.White, "4k3/P7/8/8/8/8/8/4K3")
	if _, err := ApplyMove(position, testMove(t, "a7a8")); !errors.Is(err, ErrPromotionRequired) {
		t.Fatalf("a7a8 got error %v, want %v", err, ErrPromotionRequired)
	}
	var names []string
	for _, move := range LegalMoves(position, domain.SquareAt(0, 6)) {
		names = append(names, move.String())
	}
	if want := []string{"a7a8q", "a7a8r", "a7a8b", "a7a8n"}; !slices.Equal(names, want) {
		t.Errorf("promotion choices = %v, want %v", names, want)
	}
	position = testPosition(t, domain.Black, "4k3/8/8/8/8/8/1p6/R3K3")
	next := play(t, position, "b2a1n")
	if got := next.Board[0]; got != (domain.Piece{Color: domain.Black, Type: domain.Knight}) {
		t.Errorf("piece at a1 has fields %+v, want a black knight", got)
	}
}

func TestEvaluateEndings(t *testing.T) {
	for _, test := range []struct {
		name, placement    string
		plies, repetitions int
		want               domain.Outcome
	}{
		{"mate overrides automatic draws", "7k/6Q1/5K2/8/8/8/8/8", 150, 5, domain.Outcome{Status: domain.Checkmate, InCheck: true, Winner: domain.White}},
		{"stalemate", "7k/5Q2/6K1/8/8/8/8/8", 0, 1, domain.Outcome{Status: domain.Stalemate}},
		{"only kings", "7k/8/8/8/8/8/8/K7", 0, 1, domain.Outcome{Status: domain.Draw, DrawReason: domain.InsufficientMaterial}},
		{"one knight", "7k/8/8/8/8/8/8/KN6", 0, 1, domain.Outcome{Status: domain.Draw, DrawReason: domain.InsufficientMaterial}},
		{"same-color bishops", "7k/8/6b1/8/4B3/8/2B5/K7", 0, 1, domain.Outcome{Status: domain.Draw, DrawReason: domain.InsufficientMaterial}},
		{"opposite-color bishops", "7k/8/5b2/8/4B3/8/2B5/K7", 0, 1, domain.Outcome{Status: domain.Active}},
		{"two knights", "7k/8/8/8/8/8/8/KNN5", 0, 1, domain.Outcome{Status: domain.Active}},
		{"claimable is not automatic", "k7/8/8/8/8/8/8/K6R", 149, 4, domain.Outcome{Status: domain.Active}},
		{"75 moves", "k7/8/8/8/8/8/8/K6R", 150, 1, domain.Outcome{Status: domain.Draw, DrawReason: domain.SeventyFiveMoveRule}},
	} {
		t.Run(test.name, func(t *testing.T) {
			position := testPosition(t, domain.Black, test.placement)
			position.HalfmoveClock = test.plies
			got, err := Evaluate(position, test.repetitions)
			if err != nil || got != test.want {
				t.Fatalf("Evaluate = %+v, %v; want %+v", got, err, test.want)
			}
		})
	}
}

func testPosition(t *testing.T, turn domain.Color, placement string) domain.Position {
	t.Helper()
	position := domain.Position{Turn: turn, EnPassant: domain.NoSquare, Fullmove: 1}
	pieces := map[byte]domain.PieceType{'k': domain.King, 'q': domain.Queen, 'r': domain.Rook, 'b': domain.Bishop, 'n': domain.Knight, 'p': domain.Pawn}
	rows := strings.Split(placement, "/")
	if len(rows) != 8 {
		t.Fatalf("fixture must contain eight ranks: %s", placement)
	}
	for i, row := range rows {
		file := 0
		for j := 0; j < len(row); j++ {
			symbol, color := row[j], domain.Black
			if symbol >= '1' && symbol <= '8' {
				file += int(symbol - '0')
				continue
			}
			if symbol >= 'A' && symbol <= 'Z' {
				symbol, color = symbol+('a'-'A'), domain.White
			}
			kind, ok := pieces[symbol]
			square := domain.SquareAt(file, 7-i)
			if !ok || !square.IsValid() {
				t.Fatalf("invalid piece or square in fixture: %s", placement)
			}
			position.Board[square] = domain.Piece{Color: color, Type: kind}
			file++
		}
		if file != 8 {
			t.Fatalf("fixture has invalid rank width: %s", placement)
		}
	}
	return position
}

func testMove(t *testing.T, text string) domain.Move {
	t.Helper()
	move, err := domain.ParseMove(text)
	if err != nil {
		t.Fatal(err)
	}
	return move
}

func play(t *testing.T, position domain.Position, text string) domain.Position {
	t.Helper()
	next, err := ApplyMove(position, testMove(t, text))
	if err != nil {
		t.Fatalf("play %s: %v", text, err)
	}
	return next
}

func perft(t *testing.T, position domain.Position, depth int) int {
	t.Helper()
	nodes := 0
	for from := range position.Board {
		for move := range movesFrom(position, domain.Square(from)) {
			if depth == 1 {
				nodes++
				continue
			}
			next, err := ApplyMove(position, move)
			if err != nil {
				t.Fatalf("generator yielded illegal move %s: %v", move, err)
			}
			nodes += perft(t, next, depth-1)
		}
	}
	return nodes
}
