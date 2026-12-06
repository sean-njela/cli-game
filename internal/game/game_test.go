package game_test

import (
	"testing"

	"terminal-pinball/internal/game"
)

func TestNewStartsWithThreeLivesAndBallAtLaunch(t *testing.T) {
	state := game.New().State()

	if state.BallX != 16 || state.BallY != 14 || state.Score != 0 || state.Lives != 3 || state.GameOver {
		t.Fatalf("New().State() = %+v, want launch at (16,14), score 0, three lives, and active game", state)
	}
}

func TestBallReachesBumperAndScoresAfterTenTicks(t *testing.T) {
	g := game.New()
	var state game.State
	for range 10 {
		state = g.Tick(game.Input{})
	}

	if state.BallX != 16 || state.BallY != 4 || state.Score != 1 || state.Lives != 3 {
		t.Fatalf("state after ten ticks = %+v, want bumper at (16,4), score 1, and three lives", state)
	}
}

func TestHeldRightFlipperSavesBallAtRightFlipper(t *testing.T) {
	g := game.New()
	var state game.State
	for tick := 1; tick <= 20; tick++ {
		input := game.Input{}
		if tick == 20 {
			input.RightHeld = true
		}
		state = g.Tick(input)
	}

	if state.BallX != 26 || state.BallY != 14 || state.Lives != 3 || !state.RightHeld {
		t.Fatalf("state at right flipper = %+v, want saved ball at (26,14) with three lives and right held", state)
	}
}

func TestHeldFlippersReturnBallToLeftBumperPath(t *testing.T) {
	g := game.New()
	var state game.State
	for tick := 1; tick <= 20; tick++ {
		input := game.Input{}
		if tick == 20 {
			input.RightHeld = true
		}
		state = g.Tick(input)
	}
	for tick := 1; tick <= 20; tick++ {
		input := game.Input{}
		if tick == 20 {
			input.LeftHeld = true
		}
		state = g.Tick(input)
	}

	if state.BallX != 6 || state.BallY != 14 || state.Score != 2 || state.Lives != 3 || !state.LeftHeld || state.RightHeld {
		t.Fatalf("state at left flipper = %+v, want saved ball at (6,14), score 2, three lives, and only left held", state)
	}
}

func TestReleasedFlipperClearsOnlyItsHeldState(t *testing.T) {
	g := game.New()
	g.Tick(game.Input{LeftHeld: true, RightHeld: true})
	state := g.Tick(game.Input{RightHeld: true})

	if state.LeftHeld || !state.RightHeld {
		t.Fatalf("state after releasing left = %+v, want left released and right still held", state)
	}
}

func TestMissedFlipperCostsLifeAndRelaunchesWithScorePreserved(t *testing.T) {
	g := game.New()
	var state game.State
	for range 20 {
		state = g.Tick(game.Input{})
	}

	if state.BallX != 16 || state.BallY != 14 || state.Score != 1 || state.Lives != 2 || state.GameOver {
		t.Fatalf("state after missed flipper = %+v, want relaunch at (16,14), score 1, two lives", state)
	}
}

func TestThreeMissedFlippersEndGameWithFinalScore(t *testing.T) {
	g := game.New()
	var state game.State
	for range 60 {
		state = g.Tick(game.Input{})
	}

	if state.Lives != 0 || state.Score != 3 || !state.GameOver {
		t.Fatalf("state after three missed flippers = %+v, want game over with score 3 and zero lives", state)
	}
	if got := g.Tick(game.Input{LeftHeld: true, RightHeld: true}); got != state {
		t.Fatalf("game changed after game over: got %+v, want unchanged state %+v", got, state)
	}
}
