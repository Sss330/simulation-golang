package entity

import (
	"simulation-golang/simulation_game/field"
)

type Occupier interface {
	Type() EntityType
	Pos() field.Position
}
