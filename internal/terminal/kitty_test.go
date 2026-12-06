package terminal_test

import (
	"testing"

	"terminal-pinball/internal/terminal"
)

func TestParseKeyEventTracksArrowPressRepeatAndRelease(t *testing.T) {
	cases := []struct {
		name   string
		seq    string
		key    terminal.Key
		action terminal.KeyAction
	}{
		{name: "left legacy press", seq: "\x1b[D", key: terminal.KeyLeft, action: terminal.KeyPress},
		{name: "left modified press", seq: "\x1b[1;1D", key: terminal.KeyLeft, action: terminal.KeyPress},
		{name: "left press", seq: "\x1b[1;1:1D", key: terminal.KeyLeft, action: terminal.KeyPress},
		{name: "left repeat", seq: "\x1b[1;1:2D", key: terminal.KeyLeft, action: terminal.KeyRepeat},
		{name: "left release", seq: "\x1b[1;1:3D", key: terminal.KeyLeft, action: terminal.KeyRelease},
		{name: "right legacy press", seq: "\x1b[C", key: terminal.KeyRight, action: terminal.KeyPress},
		{name: "right modified press", seq: "\x1b[1;1C", key: terminal.KeyRight, action: terminal.KeyPress},
		{name: "right press", seq: "\x1b[1;1:1C", key: terminal.KeyRight, action: terminal.KeyPress},
		{name: "right repeat", seq: "\x1b[1;1:2C", key: terminal.KeyRight, action: terminal.KeyRepeat},
		{name: "right release", seq: "\x1b[1;1:3C", key: terminal.KeyRight, action: terminal.KeyRelease},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, ok := terminal.ParseKeyEvent([]byte(tc.seq))
			if !ok || got.Key != tc.key || got.Action != tc.action {
				t.Fatalf("ParseKeyEvent(%q) = %+v, %t; want %v action %v", tc.seq, got, ok, tc.key, tc.action)
			}
		})
	}
}

func TestParseKeyEventIgnoresUnrelatedAndMalformedInput(t *testing.T) {
	for _, seq := range []string{"x", "\x1b[1;1:4D", "\x1b[1;1:1A", "\x1b[?u"} {
		if event, ok := terminal.ParseKeyEvent([]byte(seq)); ok {
			t.Errorf("ParseKeyEvent(%q) = %+v, true; want ignored input", seq, event)
		}
	}
}

func TestParseKeyEventRecognizesTerminalInterrupt(t *testing.T) {
	event, ok := terminal.ParseKeyEvent([]byte{0x03})
	if !ok || event.Key != terminal.KeyInterrupt || event.Action != terminal.KeyPress {
		t.Fatalf("ParseKeyEvent(Ctrl-C) = %+v, %t; want interrupt press", event, ok)
	}
}

func TestParseKeyboardModeResponseRequiresEventReporting(t *testing.T) {
	if flags, ok := terminal.ParseKeyboardModeResponse([]byte("\x1b[?3u")); !ok || flags&terminal.ReportEventTypes == 0 {
		t.Fatalf("ParseKeyboardModeResponse() = %b, %t; want event-type reporting", flags, ok)
	}
	if flags, ok := terminal.ParseKeyboardModeResponse([]byte("\x1b[?1u")); !ok || flags&terminal.ReportEventTypes != 0 {
		t.Fatalf("ParseKeyboardModeResponse() = %b, %t; want mode without event-type reporting", flags, ok)
	}
	if _, ok := terminal.ParseKeyboardModeResponse([]byte("\x1b[?u")); ok {
		t.Fatal("ParseKeyboardModeResponse accepted a response without flags")
	}
}

func TestHeldKeysPreserveOtherFlipperOnRelease(t *testing.T) {
	var held terminal.HeldKeys
	held.Apply(terminal.KeyEvent{Key: terminal.KeyLeft, Action: terminal.KeyPress})
	held.Apply(terminal.KeyEvent{Key: terminal.KeyRight, Action: terminal.KeyPress})
	held.Apply(terminal.KeyEvent{Key: terminal.KeyLeft, Action: terminal.KeyRelease})

	if held.Left || !held.Right {
		t.Fatalf("held keys after left release = %+v, want left false and right true", held)
	}
}
