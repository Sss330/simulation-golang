package simulation_game

import (
	"fmt"
	"simulation-golang/simulation_game/core"
	"simulation-golang/simulation_game/entity"
)

func Simulation() {
	StartGame(make(map[core.Position]core.Occupier))

}

func StartGame(simulationField map[core.Position]core.Occupier) {

	simulationField[core.Position{0, 0}] = core.Occupier(entity.Grass{})

	fmt.Println(simulationField)
}
