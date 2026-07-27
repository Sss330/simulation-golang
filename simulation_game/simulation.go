package simulation_game

import (
	"fmt"
	"simulation-golang/simulation_game/core"
	"simulation-golang/simulation_game/entity"
	"simulation-golang/simulation_game/entity/creature"
	"simulation-golang/simulation_game/field"
	"simulation-golang/simulation_game/render"
)

func Simulation() {
	StartGame(field.NewSimulationMapWithSize(20, 10))
}

func StartGame(simulationField *field.SimulationMap) {
	for i := 0; i < 10; i++ {
		position := core.Position{Width: i, Height: 0}
		grass := entity.NewGrass(position)
		addEntity(simulationField, grass)
	}

	addEntity(simulationField, entity.NewRock(core.Position{Width: 5, Height: 4}))
	addEntity(simulationField, creature.NewHerbivore(
		core.Position{Width: 2, Height: 2},
		2,
		10,
	))
	addEntity(simulationField, creature.NewPredator(
		core.Position{Width: 15, Height: 7},
		2,
		10,
		3,
	))

	fmt.Println(render.RenderMap(simulationField))
}

func addEntity(simulationField *field.SimulationMap, occupier core.Occupier) {
	if _, ok := simulationField.Add(occupier); !ok {
		fmt.Println("Не удалось добавить сущность:", occupier.Type(), occupier.Pos())
	}
}
