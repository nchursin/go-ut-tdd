package dices

type Chip struct {
	amount int
}

func NewChip(amount int) Chip {
	return Chip{amount: amount}
}

func (c Chip) Equal(other Chip) bool {
	return c.amount == other.amount
}

func (c Chip) GreaterOrEqual(other Chip) bool {
	return c.amount >= other.amount
}

func (c Chip) Add(other Chip) Chip {
	return Chip{amount: c.amount + other.amount}
}

func (c Chip) Sub(other Chip) Chip {
	return Chip{amount: c.amount - other.amount}
}

func (c Chip) Mul(value int) Chip {
	return Chip{amount: c.amount * value}
}
