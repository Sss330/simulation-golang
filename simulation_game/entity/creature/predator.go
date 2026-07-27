package creature

import "simulation-golang/simulation_game/core"

type Predator struct {
	position          core.Position
	speed             int
	hp                int
	attackMeasurement int
}

func (p *Predator) SetPos(position core.Position) {
	p.position = position
}

var _ Creature = (*Predator)(nil)

func NewPredator(position core.Position, speed, hp, attackMeasurement int) *Predator {
	return &Predator{
		position:          position,
		speed:             speed,
		hp:                hp,
		attackMeasurement: attackMeasurement,
	}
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
