package service

import (
	"errors"
	"reflect"
	"testing"

	"github.com/coderpanda101/chessmaster/internal/domain"
)

var knightCycle = []string{"g1f3", "g8f6", "f3g1", "f6g8"}

func TestUndoRestoresWholePosition(t *testing.T) {
	game := NewGameService()
	playMoves(t, game, "e2e4", "a7a6", "e4e5")
	beforeDoublePush := game.GetState()
	playMoves(t, game, "d7d5")
	beforeCapture := game.GetState()
	playMoves(t, game, "e5d6")
	for _, want := range []domain.GameState{beforeCapture, beforeDoublePush} {
		if err := game.UndoMove(); err != nil {
			t.Fatal(err)
		}
		if got := game.GetState(); !reflect.DeepEqual(got, want) {
			t.Fatalf("undo did not restore the previous position, result and history")
		}
	}
}

func TestGameLifecycleAndSnapshotIsolation(t *testing.T) {
	game := NewGameService()
	if err := game.UndoMove(); !errors.Is(err, ErrNoMoves) {
		t.Fatalf("undo at the start returned %v, want %v", err, ErrNoMoves)
	}
	playMoves(t, game, "e2e4")
	state := game.GetState()
	state.Position.Board[0] = domain.Piece{}
	state.History[0] = domain.Move{}
	if got := game.GetState(); got.Position.Board[0].Type != domain.Rook || got.History[0].String() != "e2e4" {
		t.Fatal("modifying a snapshot changed the current game")
	}
	if err := game.Resign(); err != nil {
		t.Fatal(err)
	}
	if got := game.GetState().Outcome; got.Status != domain.Resigned || got.Winner != domain.White {
		t.Fatalf("Black resigned; unexpected outcome %+v", got)
	}
	if err := game.MakeMove(moveFrom(t, "e7e5")); !errors.Is(err, ErrGameOver) {
		t.Fatalf("move after resignation returned %v, want %v", err, ErrGameOver)
	}
	game.StartGame()
	if got := game.GetState(); got.Position != domain.NewPosition() || got.Outcome.Status != domain.Active || len(got.History) != 0 {
		t.Fatal("starting a new game did not reset position, outcome and history")
	}
}

func TestClaimDrawByRepetition(t *testing.T) {
	game := NewGameService()
	playMoves(t, game, knightCycle...)
	playMoves(t, game, knightCycle[:3]...)
	before := game.GetState()
	if err := game.ClaimDraw(nil); !errors.Is(err, ErrNoDrawClaim) {
		t.Fatalf("premature draw claim returned %v, want %v", err, ErrNoDrawClaim)
	}
	announced := moveFrom(t, "f6g8")
	if err := game.ClaimDraw(&announced); err != nil {
		t.Fatalf("claim by intended move: %v", err)
	}
	after := game.GetState()
	if after.Outcome.Status != domain.Draw || after.Outcome.DrawReason != domain.ThreefoldRepetition ||
		after.Position != before.Position || !reflect.DeepEqual(after.History, before.History) {
		t.Fatal("a valid claim should end the game without playing the announced move")
	}

	game.StartGame()
	playMoves(t, game, knightCycle...)
	playMoves(t, game, knightCycle...)
	if game.GetState().Outcome.Status != domain.Active {
		t.Fatal("threefold repetition must not end the game without a claim")
	}
	if err := game.ClaimDraw(nil); err != nil {
		t.Fatalf("claim on the current position: %v", err)
	}
}

func TestFivefoldRepetitionWithUndo(t *testing.T) {
	game := NewGameService()
	for i := 0; i < 3; i++ {
		playMoves(t, game, knightCycle...)
	}
	if err := game.UndoMove(); err != nil {
		t.Fatal(err)
	}
	playMoves(t, game, "f6g8")
	if outcome := game.GetState().Outcome; outcome.Status != domain.Active {
		t.Fatalf("replaying an undone move counted as an extra repetition: %+v", outcome)
	}
	playMoves(t, game, knightCycle...)
	if outcome := game.GetState().Outcome; outcome.Status != domain.Draw || outcome.DrawReason != domain.FivefoldRepetition {
		t.Fatalf("expected automatic fivefold draw, got %+v", outcome)
	}
	if err := game.UndoMove(); err != nil {
		t.Fatal(err)
	}
	if outcome := game.GetState().Outcome; outcome.Status != domain.Active {
		t.Fatalf("undo should reopen the automatic draw, got %+v", outcome)
	}
}

func TestFiftyMoveClaimThreshold(t *testing.T) {
	game := NewGameService()
	game.position.HalfmoveClock = 99
	if err := game.ClaimDraw(nil); !errors.Is(err, ErrNoDrawClaim) {
		t.Fatalf("99 half-moves: got error %v, want %v", err, ErrNoDrawClaim)
	}
	playMoves(t, game, "g1f3")
	if err := game.ClaimDraw(nil); err != nil {
		t.Fatalf("100 half-moves: %v", err)
	}
	if reason := game.GetState().Outcome.DrawReason; reason != domain.FiftyMoveRule {
		t.Fatalf("draw reason = %q, want %q", reason, domain.FiftyMoveRule)
	}
}

func playMoves(t *testing.T, game *GameService, texts ...string) {
	t.Helper()
	for _, text := range texts {
		if err := game.MakeMove(moveFrom(t, text)); err != nil {
			t.Fatalf("play %s: %v", text, err)
		}
	}
}

func moveFrom(t *testing.T, text string) domain.Move {
	t.Helper()
	move, err := domain.ParseMove(text)
	if err != nil {
		t.Fatal(err)
	}
	return move
}
