# Terminal Pinball

A small single-player pinball game for Linux terminals running Kitty.

## Requirements

- Linux and Kitty.
- Kitty keyboard protocol support for key-release events.
- A terminal at least 34 columns wide and 20 rows tall.
- Go 1.27 or later and access to download `golang.org/x/term` v0.48.0 when building from source.

The game reports a clear startup error when the terminal is too small or does not support the required Kitty keyboard mode. It restores the terminal's raw mode and Kitty keyboard mode when it exits or handles an error or termination signal.

## Build and run

```sh
go mod tidy
go run .
```

To build a standalone executable:

```sh
go build -o terminal-pinball .
./terminal-pinball
```

## Controls

Hold the left or right arrow key to raise its matching flipper. Release the key to lower that flipper. Press Ctrl-C to exit early; terminal state is restored. The ball launches and relaunches automatically. Score points by hitting the bumper; lose a life when a flipper misses the ball. The game ends after three lost lives and displays the final score.
