package field

import (
	"simulation-golang/simulation_game/core"
)

type SimulationMap struct {
	gameMap map[core.Position]core.Occupier
}

func NewSimulationMap() SimulationMap {
	return SimulationMap{make(map[core.Position]core.Occupier)}
}
