package terminal

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"strings"

	"github.com/coderpanda101/chessmaster/internal/domain"
	"github.com/coderpanda101/chessmaster/internal/service"
)

const helpText = `Commands:
  e2e4            Move from e2 to e4
  a7a8q           Promote a pawn (q, r, b, or n)
  board           Show the current board
  moves e2        List legal moves from e2
  undo            Undo the last move
  new             Start a new game
  resign          Resign for the current player
  claim [move]    Claim a draw now or by announcing a qualifying move
  help            Show these commands
  quit            Quit
`

func Run(input io.Reader, output io.Writer) error {
	game := service.NewGameService()
	scanner := bufio.NewScanner(input)
	response := "GO CHESS\n\n" + renderBoard(game.GetState()) + "\nEnter a move like e2e4, or type help.\n"
	for {
		if _, err := io.WriteString(output, response+"> "); err != nil {
			return fmt.Errorf("write terminal output: %w", err)
		}
		if !scanner.Scan() {
			if err := scanner.Err(); err != nil {
				return fmt.Errorf("read terminal input: %w", err)
			}
			return nil
		}
		message, quit, err := executeCommand(game, scanner.Text())
		if quit {
			return nil
		}
		response = message
		if err != nil {
			response = "Error: " + err.Error() + "\n"
		}
	}
}

func executeCommand(game *service.GameService, line string) (message string, quit bool, err error) {
	fields := strings.Fields(strings.ToLower(line))
	if len(fields) == 0 {
		return "", false, nil
	}
	if len(fields) > 1 && fields[0] != "moves" && fields[0] != "claim" {
		return "", false, errors.New("unexpected arguments; type help for command usage")
	}
	switch fields[0] {
	case "board":
		return renderBoard(game.GetState()), false, nil
	case "moves":
		if len(fields) != 2 {
			return "", false, errors.New("usage: moves e2")
		}
		square, err := domain.ParseSquare(fields[1])
		if err != nil {
			return "", false, err
		}
		moves, err := game.GetLegalMoves(square)
		if err != nil {
			return "", false, err
		}
		if len(moves) == 0 {
			return fmt.Sprintf("No legal moves from %s.\n", square), false, nil
		}
		names := make([]string, len(moves))
		for i, move := range moves {
			names[i] = move.String()
		}
		return fmt.Sprintf("Legal moves from %s: %s\n", square, strings.Join(names, " ")), false, nil
	case "undo":
		if err := game.UndoMove(); err != nil {
			return "", false, err
		}
		return "Move undone.\n" + renderBoard(game.GetState()), false, nil
	case "new":
		game.StartGame()
		return "New game.\n" + renderBoard(game.GetState()), false, nil
	case "resign":
		if err := game.Resign(); err != nil {
			return "", false, err
		}
		return renderBoard(game.GetState()), false, nil
	case "claim":
		if len(fields) > 2 {
			return "", false, errors.New("usage: claim [move]")
		}
		var intended *domain.Move
		if len(fields) == 2 {
			move, err := domain.ParseMove(fields[1])
			if err != nil {
				return "", false, err
			}
			intended = &move
		}
		if err := game.ClaimDraw(intended); err != nil {
			return "", false, err
		}
		return renderBoard(game.GetState()), false, nil
	case "help":
		return helpText, false, nil
	case "quit":
		return "", true, nil
	default:
		move, err := domain.ParseMove(fields[0])
		if err != nil {
			return "", false, err
		}
		if err := game.MakeMove(move); err != nil {
			return "", false, err
		}
		return fmt.Sprintf("Move accepted: %s\n%s", move, renderBoard(game.GetState())), false, nil
	}
}
