package bfs

import (
	"simulation-golang/simulation_game/core"
	"simulation-golang/simulation_game/field"
)

func FindPath(simulationMap *field.SimulationField, startPosition core.Position, target core.EntityType) []core.Position {
	directions := []core.Position{{Width: 1, Height: 0},
		{Width: -1, Height: 0},
		{Width: 0, Height: 1},
		{Width: 0, Height: -1}}

	queue := []core.Position{startPosition}
	visited := map[core.Position]bool{
		startPosition: true,
	}

	cameFrom := make(map[core.Position]core.Position)

	for len(queue) > 0 {

		current := queue[0]
		queue = queue[1:]

		for _, direction := range directions {
			next := core.Position{
				Width:  current.Width + direction.Width,
				Height: current.Height + direction.Height,
			}
			if visited[next] || !simulationMap.IsInside(next) {
				continue
			}
			visited[next] = true
			cameFrom[next] = current

			occupier, occupied := simulationMap.Get(next)

			if occupied {
				if occupier.Type() == target {
					return restorePath(cameFrom, startPosition, next)
				}
				continue
			}
			queue = append(queue, next)
		}
	}
	return nil
}

func restorePath(cameFrom map[core.Position]core.Position, startPosition core.Position, targetPosition core.Position) []core.Position {

	path := []core.Position{targetPosition}
	currentPosition := targetPosition

	for currentPosition != startPosition {
		prevPos := cameFrom[currentPosition]
		path = append(path, prevPos)
		currentPosition = prevPos
	}

	for left, right := 0, len(path)-1; left < right; left, right = left+1, right-1 {
		path[left], path[right] = path[right], path[left]
	}

	return path
}
