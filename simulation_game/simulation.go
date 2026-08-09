package simulation_game

import (
	"fmt"
	"math/rand"
	"simulation-golang/simulation_game/core"
	"simulation-golang/simulation_game/entity"
	"simulation-golang/simulation_game/entity/creature"
	"simulation-golang/simulation_game/field"
	"simulation-golang/simulation_game/render"
	"time"
)

const (
	grassNum  = 10
	predator  = 20
	herbivore = 40
	rock      = 50
)

func Simulation() {
	StartGame(field.NewSimulationMap())
}

func StartGame(simulationMap *field.SimulationField) {
	initMap(simulationMap)
	for {
		fmt.Println(render.Map(simulationMap))

		time.Sleep(1 * time.Second)
		NextTic(simulationMap)

		fmt.Println(render.Map(simulationMap))
	}

}

func initMap(simulationMap *field.SimulationField) {

	grassAdded := 0
	for grassAdded < grassNum {
		pos := randomPosition(simulationMap)

		grass := entity.NewGrass(pos)

		if _, ok := simulationMap.Add(grass); ok {
			grassAdded++
		}
	}

	rockAdded := 0
	for rockAdded < rock {
		pos := randomPosition(simulationMap)

		rock := entity.NewRock(pos)

		if _, ok := simulationMap.Add(rock); ok {
			rockAdded++
		}
	}

	herbivoreAdded := 0
	for herbivoreAdded < herbivore {
		pos := randomPosition(simulationMap)

		grass := creature.NewHerbivore(pos)

		if _, ok := simulationMap.Add(grass); ok {
			herbivoreAdded++
		}
	}

	predatorAdded := 0
	for predatorAdded < predator {
		pos := randomPosition(simulationMap)

		grass := creature.NewPredator(pos)

		if _, ok := simulationMap.Add(grass); ok {
			predatorAdded++
		}
	}
}

func randomPosition(simulationMap *field.SimulationField) core.Position {
	return core.Position{Width: rand.Intn(simulationMap.Width()), Height: rand.Intn(simulationMap.Height())}
}

func NextTic(simulationMap *field.SimulationField) {

	for _, ocp := range simulationMap.Entities() {
		animal, ok := ocp.(creature.Creature)

		if !ok {
			continue
		}
		animal.MakeMove(simulationMap)
	}

}
