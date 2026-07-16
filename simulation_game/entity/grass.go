package entity

import (
	"simulation-golang/simulation_game/core"
)

type Grass struct {
	position core.Position
}

var _ core.Occupier = Grass{}

func (Grass) Type() core.EntityType {
	return core.GrassType
}

func (g Grass) Pos() core.Position {
	return g.position
}

func NewGrass(position core.Position) Grass {
	return Grass{position: position}
}
