package engine

import "math/rand"

type Symbol uint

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

func randomSymbol() Symbol {
	randNum := rand.Intn(NUM_SYMBOLS)
	return Symbol(randNum)
}
