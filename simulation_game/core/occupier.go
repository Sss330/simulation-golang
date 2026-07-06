package core

type Occupier interface {
	Type() EntityType
	Pos() Position
}

func doSome() {
	println("doSome")
}
