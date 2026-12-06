package terminal

import (
	"strconv"
	"strings"
)

const ReportEventTypes = 1 << 1

// Key identifies a supported control or the terminal interrupt key.
type Key uint8

const (
	KeyLeft Key = iota + 1
	KeyRight
	KeyInterrupt
)

// KeyAction identifies a key press, repeat, or release event.
type KeyAction uint8

const (
	KeyPress KeyAction = iota + 1
	KeyRepeat
	KeyRelease
)

// KeyEvent describes one supported terminal input event.
type KeyEvent struct {
	Key    Key
	Action KeyAction
}

// HeldKeys stores the current state of the two flipper controls.
type HeldKeys struct {
	Left  bool
	Right bool
}

// Apply updates the held state for one key event.
func (held *HeldKeys) Apply(event KeyEvent) {
	isDown := event.Action == KeyPress || event.Action == KeyRepeat
	switch event.Key {
	case KeyLeft:
		held.Left = isDown
	case KeyRight:
		held.Right = isDown
	}
}

// ParseKeyEvent parses one Kitty arrow event or the terminal's interrupt byte.
func ParseKeyEvent(sequence []byte) (KeyEvent, bool) {
	if len(sequence) == 1 && sequence[0] == 0x03 {
		return KeyEvent{Key: KeyInterrupt, Action: KeyPress}, true
	}
	if len(sequence) < 3 || sequence[0] != 0x1b || sequence[1] != '[' {
		return KeyEvent{}, false
	}

	final := sequence[len(sequence)-1]
	var key Key
	switch final {
	case 'D':
		key = KeyLeft
	case 'C':
		key = KeyRight
	default:
		return KeyEvent{}, false
	}

	body := string(sequence[2 : len(sequence)-1])
	action := KeyPress
	if body != "" {
		parts := strings.Split(body, ";")
		if len(parts) == 1 && parts[0] != "1" {
			return KeyEvent{}, false
		}
		if len(parts) == 2 && parts[0] == "1" {
			modifierAndEvent := strings.Split(parts[1], ":")
			if len(modifierAndEvent) > 2 {
				return KeyEvent{}, false
			}
			if modifier, err := strconv.Atoi(modifierAndEvent[0]); err != nil || modifier < 1 {
				return KeyEvent{}, false
			}
			if len(modifierAndEvent) == 2 {
				eventType, err := strconv.Atoi(modifierAndEvent[1])
				if err != nil {
					return KeyEvent{}, false
				}
				switch eventType {
				case 1:
					action = KeyPress
				case 2:
					action = KeyRepeat
				case 3:
					action = KeyRelease
				default:
					return KeyEvent{}, false
				}
			}
		} else if len(parts) != 1 {
			return KeyEvent{}, false
		}
	}
	return KeyEvent{Key: key, Action: action}, true
}

// ParseKeyboardModeResponse reads the flags from a Kitty keyboard-mode query response.
func ParseKeyboardModeResponse(response []byte) (int, bool) {
	text := string(response)
	if !strings.HasPrefix(text, "\x1b[?") || !strings.HasSuffix(text, "u") {
		return 0, false
	}
	flags, err := strconv.Atoi(strings.TrimSuffix(strings.TrimPrefix(text, "\x1b[?"), "u"))
	if err != nil {
		return 0, false
	}
	return flags, true
}
