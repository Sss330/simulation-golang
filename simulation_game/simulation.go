package simulation_game

import (
	"fmt"
	"simulation-golang/simulation_game/core"
	"simulation-golang/simulation_game/entity"
)

func Simulation() {

	sim := make(map[core.Position]core.Occupier)

	StartGame(sim)

}

func StartGame(simulationField map[core.Position]core.Occupier) {

	position := core.Position{X: 0, Y: 0}
	simulationField[position] = entity.NewGrass(position)
	fmt.Println(simulationField)
}
