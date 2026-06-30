package dices

import "math/rand"

type betEntry struct {
	player *Player
	chips  Chip
	score  int
}

type RollDiceGame struct {
	playersCount int
	bets         []betEntry
}

func NewRollDiceGame() *RollDiceGame {
	return &RollDiceGame{}
}

func (g *RollDiceGame) AddPlayer() error {
	if g.playersCount == 6 {
		return ErrTooManyPlayers
	}
	g.playersCount++
	return nil
}

func (g *RollDiceGame) RemovePlayer() {
	g.playersCount--
}

func (g *RollDiceGame) Bet(player *Player, bet Bet) error {
	if !player.Has(bet.Chips) {
		return ErrInvalidOperation
	}
	g.bets = append(g.bets, betEntry{player: player, chips: bet.Chips, score: bet.Score})
	player.Take(bet.Chips)
	return nil
}

func (g *RollDiceGame) Play() {
	winningScore := rand.Intn(5) + 1
	for _, b := range g.bets {
		if b.score == winningScore {
			b.player.Win(b.chips.Mul(6))
		}
	}
}
