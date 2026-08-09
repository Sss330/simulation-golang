package creature

import (
	"simulation-golang/simulation_game/bfs"
	"simulation-golang/simulation_game/core"
	"simulation-golang/simulation_game/field"
)

type Predator struct {
	position          core.Position
	speed             int
	hp                int
	attackMeasurement int
}

func (p *Predator) SetPos(position core.Position) {
	p.position = position
}

func NewPredator(position core.Position) *Predator {
	return &Predator{position, 1, 1, 1}
}

func (p *Predator) MakeMove(simulationMap *field.SimulationField) {
	path := bfs.FindPath(simulationMap, p.position, core.Herbivore)

	if len(path) < 2 {
		return
	} else if len(path) == 2 {
		targetPosition := path[1]
		simulationMap.Remove(targetPosition)
		return
	}
	nextPos := path[1]
	simulationMap.Move(p.position, nextPos)
}

func (Predator) Type() core.EntityType {
	return core.Predator
}

func (p Predator) Pos() core.Position {
	return p.position
}

func (p Predator) Speed() int {
	return p.speed
}

func (p Predator) Hp() int {
	return p.hp
}

func (p Predator) AttackMeasurement() int {
	return p.attackMeasurement
}
