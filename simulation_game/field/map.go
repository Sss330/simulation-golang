package field

import "simulation-golang/simulation_game/core"

const (
	defaultWidth  = 50
	defaultHeight = 20
)

type SimulationField struct {
	width    int
	height   int
	entities map[core.Position]core.Occupier
}

func NewSimulationMap() *SimulationField {
	return NewSimulationMapWithSize(defaultWidth, defaultHeight)
}

func NewSimulationMapWithSize(width, height int) *SimulationField {
	return &SimulationField{
		width:    width,
		height:   height,
		entities: make(map[core.Position]core.Occupier),
	}
}

func (field *SimulationField) Entities() []core.Occupier {
	entities := make([]core.Occupier, 0, len(field.entities))

	for _, occupier := range field.entities {
		entities = append(entities, occupier)
	}
	return entities
}

func (m *SimulationField) Width() int {
	return m.width
}

func (m *SimulationField) Height() int {
	return m.height
}

func (m *SimulationField) IsInside(pos core.Position) bool {
	return pos.Width >= 0 &&
		pos.Width < m.width &&
		pos.Height >= 0 &&
		pos.Height < m.height
}

func (m *SimulationField) IsOccupied(pos core.Position) bool {
	_, ok := m.entities[pos]
	return ok
}

func (m *SimulationField) Get(pos core.Position) (core.Occupier, bool) {
	occupier, ok := m.entities[pos]
	return occupier, ok
}

func (m *SimulationField) Add(occupier core.Occupier) (core.Occupier, bool) {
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

func (m *SimulationField) Remove(pos core.Position) {
	delete(m.entities, pos)
}

func (m *SimulationField) Move(from, to core.Position) bool {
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
