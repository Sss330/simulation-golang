package creature

import (
	"simulation-golang/simulation_game/core"
	"simulation-golang/simulation_game/field"
)

type Creature interface {
	core.Movable

	Speed() int
	Hp() int
	MakeMove(simulationMap *field.SimulationField)
}
