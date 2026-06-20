package entity

import (
	"simulation-golang/simulation_game/core"
)

type Grass struct {
	core.Occupier
}

func (g Grass) Type() core.EntityType {
	return core.GrassType
}

func (g Grass) Pos() core.Position {
	return core.Position{}
}

func newGrass() Grass {
	return Grass{}
}
