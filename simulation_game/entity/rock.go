package entity

import (
	"simulation-golang/simulation_game/core"
)

type Rock struct {
	position core.Position
}

var _ core.Occupier = Rock{}

func (r Rock) Pos() core.Position {
	return r.position
}

func (Rock) Type() core.EntityType {
	return core.RockType
}

func NewRock(position core.Position) Rock {
	return Rock{position: position}
}
