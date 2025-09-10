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

func WinGame(payline PayLine, symbol Symbol, count int) *Game {
	g := RandomGame()

	g.FillPayLine(payline, count, symbol)
	return g
}

func winOrLose() bool {
	// 50/50 chance
	return rand.Intn(1) == 1
}

func Play() *Game {
	win := winOrLose()
	if !win {
		return RandomGame()
	}

	payline := randomPayLine()
	symbol := randomSymbol()

	// random count between 3 and 5
	count := rand.Intn(3) + 3

	return WinGame(payline, symbol, count)
}
