package engine

import (
	"fmt"
	"math/rand"
)

const (
	NUM_REELS = 5
	NUM_ROWS  = 3
)

type Game struct {
	GameID    string                      `json:"game_id"`
	State     [NUM_ROWS][NUM_REELS]Symbol `json:"state"`
	Bet       float64                     `json:"bet"`
	WinAmount float64                     `json:"win_amount"`
	Balance   float64                     `json:"balance"`
}

type PreviousState struct {
	GameID    string  `json:"game_id"`
	Balance   float64 `json:"balance"`
	WinAmount float64 `json:"win_amount"`
}

func (g *Game) FillPayLine(payline PayLine, count int, symbol Symbol) {
	for i := 0; i < count; i++ {
		row := payline[i][0]
		col := payline[i][1]
		g.State[row][col] = symbol
	}
}

func Start() *PreviousState {
	gameID := fmt.Sprintf("game_%d", rand.Intn(1000000))
	initialBalance := 2000.0

	return &PreviousState{
		GameID:    gameID,
		Balance:   initialBalance,
		WinAmount: 0,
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
	return rand.Intn(2) == 1
}

func Play(prev *PreviousState, bet float64) (*Game, error) {
	if bet <= 0 {
		return nil, fmt.Errorf("bet must be greater than 0")
	}
	if bet > prev.Balance {
		return nil, fmt.Errorf("bet cannot be greater than balance")
	}
	win := winOrLose()
	var game *Game
	if !win {
		game = RandomGame()
		game.GameID = prev.GameID
		game.Bet = bet
		game.Balance = prev.Balance - bet
		game.WinAmount = 0
		return game, nil
	}

	payline := randomPayLine()
	symbol := randomSymbol()

	// random count between 3 and 5
	count := rand.Intn(3) + 3

	game = WinGame(payline, symbol, count)
	game.GameID = prev.GameID
	game.Bet = bet
	winAmount := getSymbolPayout(symbol, count, bet)
	game.WinAmount = winAmount
	game.Balance = prev.Balance - bet + winAmount

	return game, nil
}
