package engine

const (
	NUM_REELS = 5
	NUM_ROWS  = 3
)

type Game struct {
	State [NUM_ROWS][NUM_REELS]Symbol
}

func RandomGame() *Game {
	g := &Game{}
	for r := 0; r < NUM_ROWS; r++ {
		for c := 0; c < NUM_REELS; c++ {
			g.State[r][c] = randomSymbol()
		}
	}
	return g
}
