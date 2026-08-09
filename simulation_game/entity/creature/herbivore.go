package creature

import (
	"simulation-golang/simulation_game/bfs"
	"simulation-golang/simulation_game/core"
	"simulation-golang/simulation_game/field"
)

type Herbivore struct {
	position core.Position
	speed    int
	hp       int
}

func (h *Herbivore) SetPos(position core.Position) {
	h.position = position
}

func NewHerbivore(position core.Position) *Herbivore {
	return &Herbivore{position, 1, 1}
}

func (h *Herbivore) MakeMove(simulationMap *field.SimulationField) {

	path := bfs.FindPath(simulationMap, h.position, core.GrassType)

	if len(path) < 2 {
		return
	} else if len(path) == 2 {
		targetPosition := path[1]
		simulationMap.Remove(targetPosition)
		return
	}

	nextPos := path[1]
	simulationMap.Move(h.position, nextPos)
}

func (h Herbivore) Type() core.EntityType {
	return core.Herbivore
}

func (h Herbivore) Pos() core.Position {
	return h.position
}

func (h Herbivore) Speed() int {
	return h.speed
}

func (h Herbivore) Hp() int {
	return h.hp
}
