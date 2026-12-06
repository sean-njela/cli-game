package terminal

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"os"
	"os/signal"
	"syscall"
	"time"

	"golang.org/x/term"
	"terminal-pinball/internal/game"
)

const keyboardModeFlags = ReportEventTypes
const keyboardProbeTimeout = 300 * time.Millisecond

// Run starts one Kitty terminal game session and restores terminal state on exit.
func Run() (runErr error) {
	fd := int(os.Stdin.Fd())
	if !term.IsTerminal(fd) {
		return errors.New("Terminal Pinball must run inside Kitty on Linux")
	}
	width, height, err := term.GetSize(fd)
	if err != nil {
		return fmt.Errorf("read terminal size: %w", err)
	}
	if width < MinTerminalWidth || height < MinTerminalHeight {
		return fmt.Errorf("terminal must be at least %d columns by %d rows", MinTerminalWidth, MinTerminalHeight)
	}

	signals := make(chan os.Signal, 1)
	signal.Notify(signals, os.Interrupt, syscall.SIGTERM)
	defer signal.Stop(signals)

	previous, err := term.MakeRaw(fd)
	if err != nil {
		return fmt.Errorf("enable raw terminal mode: %w", err)
	}
	defer func() {
		if _, err := fmt.Fprint(os.Stdout, "\r\n"); err != nil {
			runErr = errors.Join(runErr, fmt.Errorf("move to next terminal line: %w", err))
		}
		if err := term.Restore(fd, previous); err != nil {
			runErr = errors.Join(runErr, fmt.Errorf("restore terminal settings: %w", err))
		}
	}()

	restoreKeyboard, err := enableKeyboardMode()
	if err != nil {
		return err
	}
	defer func() {
		if err := restoreKeyboard(); err != nil {
			runErr = errors.Join(runErr, fmt.Errorf("restore Kitty keyboard mode: %w", err))
		}
	}()

	gameSession := game.New()
	held := HeldKeys{}
	state := gameSession.State()
	if err := draw(state, width, height); err != nil {
		return err
	}

	events := make(chan KeyEvent, 32)
	readErrors := make(chan error, 1)
	go readKeyEvents(os.Stdin, events, readErrors)

	ticker := time.NewTicker(100 * time.Millisecond)
	defer ticker.Stop()

	for {
		select {
		case event := <-events:
			if event.Key == KeyInterrupt {
				return nil
			}
			held.Apply(event)
		case err := <-readErrors:
			return fmt.Errorf("read Kitty keyboard input: %w", err)
		case <-signals:
			return nil
		case <-ticker.C:
			state = gameSession.Tick(game.Input{LeftHeld: held.Left, RightHeld: held.Right})
			if err := draw(state, width, height); err != nil {
				return err
			}
			if state.GameOver {
				return nil
			}
		}
	}
}

func draw(state game.State, width int, height int) error {
	output, err := Render(state, width, height)
	if err != nil {
		return err
	}
	if _, err := fmt.Fprint(os.Stdout, "\x1b[H\x1b[2J", output); err != nil {
		return fmt.Errorf("render terminal output: %w", err)
	}
	return nil
}

func enableKeyboardMode() (func() error, error) {
	if _, err := fmt.Fprint(os.Stdout, "\x1b[?u"); err != nil {
		return nil, fmt.Errorf("query Kitty keyboard support: %w", err)
	}
	if _, err := readKeyboardModeFlags(os.Stdin, keyboardProbeTimeout); err != nil {
		return nil, errors.New("Kitty keyboard protocol is unavailable; run this game in Kitty")
	}

	if _, err := fmt.Fprintf(os.Stdout, "\x1b[>%du", keyboardModeFlags); err != nil {
		return nil, fmt.Errorf("enable Kitty key-release reporting: %w", err)
	}
	restore := func() error {
		if _, err := fmt.Fprint(os.Stdout, "\x1b[<u"); err != nil {
			return fmt.Errorf("pop Kitty keyboard mode: %w", err)
		}
		return nil
	}
	if _, err := fmt.Fprint(os.Stdout, "\x1b[?u"); err != nil {
		restoreErr := restore()
		return nil, errors.Join(fmt.Errorf("query enabled Kitty keyboard mode: %w", err), restoreErr)
	}
	flags, err := readKeyboardModeFlags(os.Stdin, keyboardProbeTimeout)
	if err != nil || flags&ReportEventTypes == 0 {
		restoreErr := restore()
		if err != nil {
			return nil, errors.Join(errors.New("Kitty keyboard protocol does not support key-release reporting"), err, restoreErr)
		}
		return nil, errors.Join(errors.New("Kitty keyboard protocol does not support key-release reporting"), restoreErr)
	}
	return restore, nil
}

func readKeyboardModeFlags(input *os.File, timeout time.Duration) (int, error) {
	fd := int(input.Fd())
	if err := syscall.SetNonblock(fd, true); err != nil {
		return 0, fmt.Errorf("enable nonblocking keyboard probe: %w", err)
	}
	defer syscall.SetNonblock(fd, false)

	deadline := time.Now().Add(timeout)
	buffer := make([]byte, 0, 64)
	chunk := make([]byte, 64)
	for time.Now().Before(deadline) {
		n, err := syscall.Read(fd, chunk)
		if err != nil {
			if errors.Is(err, syscall.EAGAIN) || errors.Is(err, syscall.EWOULDBLOCK) {
				time.Sleep(10 * time.Millisecond)
				continue
			}
			return 0, err
		}
		buffer = append(buffer, chunk[:n]...)
		if flags, ok := findKeyboardModeResponse(buffer); ok {
			return flags, nil
		}
	}
	return 0, errors.New("Kitty keyboard-mode query timed out")
}

func findKeyboardModeResponse(buffer []byte) (int, bool) {
	for start := 0; start+3 < len(buffer); start++ {
		if buffer[start] != 0x1b || buffer[start+1] != '[' || buffer[start+2] != '?' {
			continue
		}
		for end := start + 3; end < len(buffer); end++ {
			if buffer[end] == 'u' {
				return ParseKeyboardModeResponse(buffer[start : end+1])
			}
		}
	}
	return 0, false
}

func readKeyEvents(input io.Reader, events chan<- KeyEvent, readErrors chan<- error) {
	reader := bufio.NewReader(input)
	for {
		first, err := reader.ReadByte()
		if err != nil {
			readErrors <- err
			return
		}
		if first != 0x1b {
			if event, ok := ParseKeyEvent([]byte{first}); ok {
				events <- event
			}
			continue
		}
		second, err := reader.ReadByte()
		if err != nil {
			readErrors <- err
			return
		}
		if second != '[' {
			continue
		}

		sequence := []byte{first, second}
		for len(sequence) < 32 {
			value, err := reader.ReadByte()
			if err != nil {
				readErrors <- err
				return
			}
			sequence = append(sequence, value)
			if value >= 0x40 && value <= 0x7e {
				break
			}
		}
		if event, ok := ParseKeyEvent(sequence); ok {
			events <- event
		}
	}
}
