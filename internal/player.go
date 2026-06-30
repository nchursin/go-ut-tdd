package dices

type IRollDiceGame interface {
	AddPlayer() error
	RemovePlayer()
}

type Player struct {
	currentGame    IRollDiceGame
	availableChips Chip
}

func NewPlayer() *Player {
	return &Player{
		availableChips: NewChip(0),
	}
}

func (p *Player) IsInGame() bool {
	return p.currentGame != nil
}

func (p *Player) Join(game IRollDiceGame) error {
	if p.IsInGame() {
		return ErrInvalidOperation
	}
	if err := game.AddPlayer(); err != nil {
		return err
	}
	p.currentGame = game
	return nil
}

func (p *Player) LeaveGame() error {
	if !p.IsInGame() {
		return ErrInvalidOperation
	}
	p.currentGame.RemovePlayer()
	p.currentGame = nil
	return nil
}

func (p *Player) Buy(chips Chip) {
	p.availableChips = chips
}

func (p *Player) Has(chips Chip) bool {
	return p.availableChips.GreaterOrEqual(chips)
}

func (p *Player) Take(chips Chip) {
	p.availableChips = p.availableChips.Sub(chips)
}

func (p *Player) Win(chips Chip) {
	p.availableChips = p.availableChips.Add(chips)
}
