package creature

import (
	"simulation-golang/simulation_game/core"
)

type Creature interface {
	core.Movable

	Speed() int
	Hp() int
}
