package terminal_test

import (
	"strings"
	"testing"

	"terminal-pinball/internal/game"
	"terminal-pinball/internal/terminal"
)

func TestRenderShowsTableStatusAndControls(t *testing.T) {
	state := game.New().State()
	output, err := terminal.Render(state, 34, 20)
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}
	for _, want := range []string{"+", "O", "*", "LIVES: 3", "SCORE: 0", "LEFT/RIGHT ARROWS: HOLD TO FLIP"} {
		if !strings.Contains(output, want) {
			t.Errorf("Render() output missing %q:\n%s", want, output)
		}
	}
}

func TestRenderRejectsTerminalBelowMinimumSize(t *testing.T) {
	if _, err := terminal.Render(game.New().State(), 33, 20); err == nil {
		t.Fatal("Render() accepted a terminal narrower than 34 columns")
	}
	if _, err := terminal.Render(game.New().State(), 34, 19); err == nil {
		t.Fatal("Render() accepted a terminal shorter than 20 rows")
	}
}

func TestRenderShowsFinalScoreAfterGameOver(t *testing.T) {
	state := game.New().State()
	state.Score = 12
	state.Lives = 0
	state.GameOver = true
	output, err := terminal.Render(state, 34, 20)
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}
	if !strings.Contains(output, "GAME OVER") || !strings.Contains(output, "FINAL SCORE: 12") {
		t.Fatalf("Render() output = %q, want game-over state and final score", output)
	}
}

func TestRenderUsesCarriageReturnLineFeedsWithoutScrolling(t *testing.T) {
	output, err := terminal.Render(game.New().State(), 34, 20)
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}
	if got := strings.Count(output, "\r\n"); got != 19 {
		t.Fatalf("Render() has %d CRLF separators, want 19 for a 20-row frame", got)
	}
	if strings.HasSuffix(output, "\n") {
		t.Fatal("Render() ends with a newline and would scroll a 20-row terminal")
	}
	if strings.Contains(strings.ReplaceAll(output, "\r\n", ""), "\n") {
		t.Fatal("Render() contains a bare line feed")
	}
}
