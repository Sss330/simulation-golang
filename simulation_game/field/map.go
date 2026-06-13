package field

import (
	"simulation-golang/simulation_game/entity"
)

type SimulationMap struct {
	gameMap map[Position]entity.Occupier
}
