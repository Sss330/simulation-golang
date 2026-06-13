package simulation_game

import (
	"fmt"
	"simulation-golang/simulation_game/field"
)

func Simulation() {
	go StartGame(make(map[field.Position]int))

}

func StartGame(simulationField map[field.Position]int) {

	fmt.Println(simulationField)
}
