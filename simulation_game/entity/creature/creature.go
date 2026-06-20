package creature

import (
	"simulation-golang/simulation_game/core"
)

type Creature interface {
	core.Occupier

	Speed() int
	Hp() int
}
