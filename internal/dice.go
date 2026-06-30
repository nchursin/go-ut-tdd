package dices

import "math/rand"

type Dice struct{}

func (d Dice) Roll() int {
	return rand.Intn(5) + 1
}
