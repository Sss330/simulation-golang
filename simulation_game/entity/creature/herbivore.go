package creature

import "simulation-golang/simulation_game/core"

type Herbivore struct {
	position core.Position
	speed    int
	hp       int
}

func (h *Herbivore) SetPos(position core.Position) {
	h.position = position
}

var _ Creature = (*Herbivore)(nil)

func NewHerbivore(position core.Position, speed, hp int) *Herbivore {
	return &Herbivore{position: position, speed: speed, hp: hp}
}

func (Herbivore) Type() core.EntityType {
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
