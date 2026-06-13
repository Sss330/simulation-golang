package entity

type EntityType string

const (
	GrassType EntityType = "grass"
	RockType  EntityType = "rock"
	TreeType  EntityType = "tree"
	Predator  EntityType = "predator"
	Herbivore EntityType = "herbivore"
)
