package entity

import (
	"simulation-golang/simulation_game/core"
)

type Rock struct {
	position core.Position
}

func (r Rock) Position() core.Position {
	return r.position
}

func (t core.EntityType) EntityType() core.EntityType {
	return core.RockType
}
