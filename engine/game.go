package engine

import "math/rand"

const (
	NUM_REELS = 5
	NUM_ROWS  = 3
)

type Game struct {
	State [NUM_ROWS][NUM_REELS]Symbol
}

func (g *Game) FillPayLine(payline PayLine, count int, symbol Symbol) {
	for i := 0; i < count; i++ {
		row := payline[i][0]
		col := payline[i][1]
		g.State[row][col] = symbol
	}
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

func GameWithRandomPayLine() *Game {
	g := RandomGame()
	payline := randomPayLine()
	symbol := randomSymbol()

	// random count between 3 and 5
	count := 3 + rand.Intn(3)
	g.FillPayLine(payline, count, symbol)
	return g
}
