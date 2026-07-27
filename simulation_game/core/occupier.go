package core

type Occupier interface {
	Type() EntityType
	Pos() Position
}

type Movable interface {
	Occupier
	SetPos(position Position)
}
