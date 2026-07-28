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
	for i := 0; i < simulationMap.Width(); i++ {
		for j := 0; j < simulationMap.Height(); j++ {

			for i := 0; i < grassNum; i++ {
				pos := core.Position{Width: rand.Intn(i), Height: rand.Intn(j)}

				grass := entity.NewGrass(pos)
				addEntity(simulationMap, grass)
			}

			for i := 0; i < rock; i++ {
				pos := core.Position{Width: rand.Intn(i), Height: rand.Intn(j)}

				grass := entity.NewRock(pos)
				addEntity(simulationMap, grass)
			}

			for i := 0; i < predator; i++ {
				pos := core.Position{Width: rand.Intn(i), Height: rand.Intn(j)}

				grass := creature.NewPredator(pos)
				addEntity(simulationMap, grass)
			}

			for i := 0; i < herbivore; i++ {
				pos := core.Position{Width: rand.Intn(i), Height: rand.Intn(j)}

				grass := creature.NewHerbivore(pos)
				addEntity(simulationMap, grass)
			}

		}
	}
}

func addEntity(simulationField *field.SimulationMap, occupier core.Occupier) {
	if _, ok := simulationField.Add(occupier); !ok {
		fmt.Println("Не удалось добавить сущность:", occupier.Type(), occupier.Pos())
	}
}
