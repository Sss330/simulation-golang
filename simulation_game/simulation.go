package simulation_game

import (
	"fmt"
	"math/rand"
	"simulation-golang/simulation_game/core"
	"simulation-golang/simulation_game/entity"
	"simulation-golang/simulation_game/entity/creature"
	"simulation-golang/simulation_game/field"
	"simulation-golang/simulation_game/render"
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

func StartGame(simulationMap *field.SimulationMap) {
	initMap(simulationMap)
	fmt.Println(render.RenderMap(simulationMap))
}

func initMap(simulationMap *field.SimulationMap) {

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

func randomPosition(simulationMap *field.SimulationMap) core.Position {
	return core.Position{Width: rand.Intn(simulationMap.Width()), Height: rand.Intn(simulationMap.Height())}
}

func addEntity(simulationField *field.SimulationMap, occupier core.Occupier) {
	if _, ok := simulationField.Add(occupier); !ok {
		fmt.Println("Не удалось добавить сущность:", occupier.Type(), occupier.Pos())
	}
}
