package terminal

import (
	"errors"
	"io"
	"strings"
	"testing"
	"testing/iotest"
)

func TestPlayThroughCheckmate(t *testing.T) {
	var output strings.Builder
	input := strings.NewReader("MoVeS E2\na9a8\ne7e5\nf2f3\ne7e5\ng2g4\nd8h4\ne2e4\nundo\nresign\nnew\nquit\ne2e4\n")
	if err := Run(input, &output); err != nil {
		t.Fatal(err)
	}
	transcript := output.String()
	for _, want := range []string{
		"8  r n b q k b n r\n7  p p p p p p p p",
		"2  P P P P P P P P\n1  R N B Q K B N R",
		"Current player: White\nStatus: Active",
		"Legal moves from e2: e2e3 e2e4",
		`Error: invalid square: "a9"`,
		"Error: that piece belongs to the other player",
		"Move accepted: f2f3",
		"Current player: Black\nStatus: Active",
		"Move accepted: e7e5",
		"Move accepted: g2g4",
		"Move accepted: d8h4",
		"Status: Checkmate. Black wins.",
		"Error: the game is over",
		"Move undone.",
		"Status: Resigned. White wins.",
		"New game.",
		"Current player: White\nStatus: Active",
	} {
		next := strings.Index(transcript, want)
		if next < 0 {
			t.Fatalf("did not find %q in sequence; complete output:\n%s", want, output.String())
		}
		transcript = transcript[next+len(want):]
	}
	if strings.Contains(output.String(), "Move accepted: e2e4") {
		t.Fatal("accepted a move after checkmate or after quit")
	}
}

func TestRunReturnsInputFailure(t *testing.T) {
	failure := errors.New("input unavailable")
	if err := Run(iotest.ErrReader(failure), io.Discard); !errors.Is(err, failure) {
		t.Fatalf("Run returned %v, want %v", err, failure)
	}
}
