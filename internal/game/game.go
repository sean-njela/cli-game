package game

const (
	BoardWidth   = 32
	BoardHeight  = 16
	InitialLives = 3

	bumperX       = 16
	bumperY       = 4
	leftFlipperX  = 6
	rightFlipperX = 26
	flipperY      = 14
	drainY        = 15
)

// Input describes which flipper keys are held during a game tick.
type Input struct {
	LeftHeld  bool
	RightHeld bool
}

// State is the visible state of one game session.
type State struct {
	BallX     int
	BallY     int
	Score     int
	Lives     int
	LeftHeld  bool
	RightHeld bool
	GameOver  bool
}

// Game owns the deterministic rules and ball direction for one session.
type Game struct {
	state State
	dx    int
	dy    int
}

// New starts a game with three lives and a ball at the launch position.
func New() *Game {
	return &Game{
		state: State{BallX: 16, BallY: 14, Lives: InitialLives},
		dy:    -1,
	}
}

// State returns a copy of the current visible game state.
func (g *Game) State() State {
	return g.state
}

// Tick applies held keys, moves the ball one cell, resolves collisions, and returns the visible state.
func (g *Game) Tick(input Input) State {
	if g.state.GameOver {
		return g.state
	}

	g.state.LeftHeld = input.LeftHeld
	g.state.RightHeld = input.RightHeld

	nextX := g.state.BallX + g.dx
	nextY := g.state.BallY + g.dy
	if nextX < 0 || nextX >= BoardWidth {
		g.dx = -g.dx
		nextX = g.state.BallX + g.dx
	}
	if nextY < 0 {
		g.dy = -g.dy
		nextY = g.state.BallY + g.dy
	}

	g.state.BallX = nextX
	g.state.BallY = nextY

	if nextX == bumperX && nextY == bumperY {
		g.state.Score++
		g.dy = -g.dy
		if g.dx == 0 {
			g.dx = 1
		}
		return g.state
	}

	if nextY == flipperY && nextX == leftFlipperX {
		if g.state.LeftHeld {
			g.dx = 1
			g.dy = -1
		} else {
			g.loseLife()
		}
		return g.state
	}
	if nextY == flipperY && nextX == rightFlipperX {
		if g.state.RightHeld {
			g.dx = -1
			g.dy = -1
		} else {
			g.loseLife()
		}
		return g.state
	}
	if nextY >= drainY {
		g.loseLife()
	}
	return g.state
}

func (g *Game) loseLife() {
	g.state.Lives--
	g.state.GameOver = g.state.Lives == 0
	if !g.state.GameOver {
		g.state.BallX = 16
		g.state.BallY = 14
		g.dx = 0
		g.dy = -1
	}
}
