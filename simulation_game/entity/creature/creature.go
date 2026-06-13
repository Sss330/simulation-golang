package creature

import (
	"simulation-golang/simulation_game/entity"
)

type Creature interface {
	entity.Occupier

	Speed() int
	Hp() int
}
