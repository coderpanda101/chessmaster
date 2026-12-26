package service

import (
	"errors"
	"fmt"

	"github.com/coderpanda101/chessmaster/internal/domain"
	"github.com/coderpanda101/chessmaster/internal/engine"
)

var (
	ErrGameOver    = errors.New("the game is over; use undo or start a new game")
	ErrNoMoves     = errors.New("there is no move to undo")
	ErrNoDrawClaim = errors.New("a draw cannot be claimed by repetition or the 50-move rule")
)

type GameService struct {
	position    domain.Position
	outcome     domain.Outcome
	history     []playedMove
	repetitions map[domain.Position]int
}

type playedMove struct {
	move             domain.Move
	previousPosition domain.Position
	previousOutcome  domain.Outcome
}

func NewGameService() *GameService {
	game := &GameService{}
	game.StartGame()
	return game
}

func (g *GameService) StartGame() {
	g.position = domain.NewPosition()
	g.outcome = domain.Outcome{Status: domain.Active}
	g.history = nil
	g.repetitions = map[domain.Position]int{engine.RepetitionKey(g.position): 1}
}

func (g *GameService) MakeMove(move domain.Move) error {
	if g.outcome.Status != domain.Active {
		return ErrGameOver
	}
	next, err := engine.ApplyMove(g.position, move)
	if err != nil {
		return err
	}
	key := engine.RepetitionKey(next)
	repetitions := g.repetitions[key] + 1
	outcome, err := engine.Evaluate(next, repetitions)
	if err != nil {
		return err
	}
	g.history = append(g.history, playedMove{
		move:             move,
		previousPosition: g.position,
		previousOutcome:  g.outcome,
	})
	g.position, g.outcome = next, outcome
	g.repetitions[key] = repetitions
	return nil
}

func (g *GameService) GetState() domain.GameState {
	history := make([]domain.Move, len(g.history))
	for i, entry := range g.history {
		history[i] = entry.move
	}
	return domain.GameState{Position: g.position, Outcome: g.outcome, History: history}
}

func (g *GameService) GetLegalMoves(from domain.Square) ([]domain.Move, error) {
	if g.outcome.Status != domain.Active {
		return nil, ErrGameOver
	}
	if !from.IsValid() {
		return nil, domain.ErrInvalidSquare
	}
	return engine.LegalMoves(g.position, from), nil
}

func (g *GameService) UndoMove() error {
	last := len(g.history) - 1
	if last < 0 {
		return ErrNoMoves
	}
	key := engine.RepetitionKey(g.position)
	g.repetitions[key]--
	if g.repetitions[key] == 0 {
		delete(g.repetitions, key)
	}
	entry := g.history[last]
	g.position, g.outcome = entry.previousPosition, entry.previousOutcome
	g.history = g.history[:last]
	return nil
}

func (g *GameService) Resign() error {
	if g.outcome.Status != domain.Active {
		return ErrGameOver
	}
	g.outcome.Status = domain.Resigned
	g.outcome.Winner = g.position.Turn.Opponent()
	return nil
}

func (g *GameService) ClaimDraw(intended *domain.Move) error {
	if g.outcome.Status != domain.Active {
		return ErrGameOver
	}
	position := g.position
	if intended != nil {
		next, err := engine.ApplyMove(position, *intended)
		if err != nil {
			return fmt.Errorf("cannot claim with %s: %w", intended, err)
		}
		position = next
	}
	repetitions := g.repetitions[engine.RepetitionKey(position)]
	if intended != nil {
		repetitions++
	}
	reason := engine.ClaimableDraw(position, repetitions)
	if reason == "" {
		return ErrNoDrawClaim
	}
	g.outcome.Status, g.outcome.DrawReason = domain.Draw, reason
	return nil
}
