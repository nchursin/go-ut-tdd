package dices

import "errors"

var ErrInvalidOperation = errors.New("invalid operation")
var ErrTooManyPlayers = errors.New("в игре не может быть больше 6 игроков")
