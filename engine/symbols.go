package engine

import "math/rand"

type Symbol uint

type SymbolPayout struct {
	Symbol Symbol
	Payout map[int]float64
}

const (
	SymbolGladiator Symbol = iota
	SymbolJewel
	SymbolLion
	SymbolSword
	SymbolShield
	SymbolCup
	SymbolBerries
)

const (
	NUM_SYMBOLS = 7
)

var SymbolPayouts = []SymbolPayout{
	{
		Symbol: SymbolGladiator,
		Payout: map[int]float64{
			3: 1,
			4: 10,
			5: 66.67,
		},
	},
	{
		Symbol: SymbolJewel,
		Payout: map[int]float64{
			3: 1,
			4: 6.67,
			5: 33.33,
		},
	},
	{
		Symbol: SymbolLion,
		Payout: map[int]float64{
			3: 0.67,
			4: 3.33,
			5: 13.33,
		},
	},
	{
		Symbol: SymbolSword,
		Payout: map[int]float64{
			3: 0.67,
			4: 2,
			5: 8,
		},
	},
	{
		Symbol: SymbolShield,
		Payout: map[int]float64{
			3: 0.33,
			4: 1,
			5: 5,
		},
	},
	{
		Symbol: SymbolCup,
		Payout: map[int]float64{
			3: 0.33,
			4: 0.67,
			5: 2,
		},
	},
	{
		Symbol: SymbolBerries,
		Payout: map[int]float64{
			3: 0.33,
			4: 0.67,
			5: 2,
		},
	},
}

func randomSymbol() Symbol {
	randNum := rand.Intn(NUM_SYMBOLS)
	return Symbol(randNum)
}

func getSymbolPayout(symbol Symbol, matches int, bet float64) float64 {
	for _, sp := range SymbolPayouts {
		if sp.Symbol == symbol {
			if multiplier, ok := sp.Payout[matches]; ok {
				return multiplier * bet
			}
			break
		}
	}
	return 0
}
