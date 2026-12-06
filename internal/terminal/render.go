package terminal

import (
	"bytes"
	"fmt"
	"strings"

	"terminal-pinball/internal/game"
)

const (
	MinTerminalWidth  = 34
	MinTerminalHeight = 20
)

// Render draws the fixed table and status, or returns an error for a small terminal.
func Render(state game.State, width int, height int) (string, error) {
	if width < MinTerminalWidth || height < MinTerminalHeight {
		return "", fmt.Errorf("terminal must be at least %d columns by %d rows", MinTerminalWidth, MinTerminalHeight)
	}

	var output bytes.Buffer
	border := "+" + strings.Repeat("-", game.BoardWidth) + "+"
	output.WriteString(border)
	output.WriteString("\r\n")
	for y := 0; y < game.BoardHeight; y++ {
		cells := make([]rune, game.BoardWidth)
		for x := range cells {
			cells[x] = ' '
		}
		if y == game.BoardHeight-1 {
			for x := range cells {
				cells[x] = '-'
			}
		}
		if y == 4 {
			cells[16] = '*'
		}
		if y == 14 {
			cells[6] = 'L'
			cells[26] = 'R'
			if state.LeftHeld {
				cells[6] = '<'
			}
			if state.RightHeld {
				cells[26] = '>'
			}
		}
		if state.BallY == y && state.BallX >= 0 && state.BallX < game.BoardWidth {
			cells[state.BallX] = 'O'
		}
		output.WriteByte('|')
		output.WriteString(string(cells))
		output.WriteString("|\r\n")
	}
	output.WriteString(border)
	output.WriteString("\r\n")
	fmt.Fprintf(&output, "SCORE: %d  LIVES: %d", state.Score, state.Lives)
	output.WriteString("\r\n")
	if state.GameOver {
		fmt.Fprintf(&output, "GAME OVER - FINAL SCORE: %d", state.Score)
	} else {
		output.WriteString("LEFT/RIGHT ARROWS: HOLD TO FLIP")
	}
	return output.String(), nil
}
