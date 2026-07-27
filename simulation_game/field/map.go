package field

import "simulation-golang/simulation_game/core"

const (
	defaultWidth  = 50
	defaultHeight = 25
)

type SimulationMap struct {
	width    int
	height   int
	entities map[core.Position]core.Occupier
}

func NewSimulationMap() *SimulationMap {
	return NewSimulationMapWithSize(defaultWidth, defaultHeight)
}

func NewSimulationMapWithSize(width, height int) *SimulationMap {
	return &SimulationMap{
		width:    width,
		height:   height,
		entities: make(map[core.Position]core.Occupier),
	}
}

func (m *SimulationMap) Width() int {
	return m.width
}

func (m *SimulationMap) Height() int {
	return m.height
}

func (m *SimulationMap) IsInside(pos core.Position) bool {
	return pos.Width >= 0 &&
		pos.Width < m.width &&
		pos.Height >= 0 &&
		pos.Height < m.height
}

func (m *SimulationMap) IsOccupied(pos core.Position) bool {
	_, ok := m.entities[pos]
	return ok
}

func (m *SimulationMap) Get(pos core.Position) (core.Occupier, bool) {
	occupier, ok := m.entities[pos]
	return occupier, ok
}

func (m *SimulationMap) Add(occupier core.Occupier) (core.Occupier, bool) {
	if occupier == nil {
		return nil, false
	}

	pos := occupier.Pos()
	if !m.IsInside(pos) || m.IsOccupied(pos) {
		return nil, false
	}
	m.entities[pos] = occupier

	return occupier, true
}

func (m *SimulationMap) Remove(pos core.Position) {
	delete(m.entities, pos)
}

func (m *SimulationMap) Move(from, to core.Position) bool {
	if !m.IsInside(from) || !m.IsInside(to) || m.IsOccupied(to) {
		return false
	}

	occupier, found := m.Get(from)
	if !found {
		return false
	}

	movable, canMove := occupier.(core.Movable)
	if !canMove {
		return false
	}

	delete(m.entities, from)
	movable.SetPos(to)
	m.entities[to] = movable
	return true
}
