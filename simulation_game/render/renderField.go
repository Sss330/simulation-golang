package render

import (
	"simulation-golang/simulation_game/core"
	"simulation-golang/simulation_game/field"
	"strings"
)

const (
	emptyCellSticker = "⚫"
)

var entityStickers = map[core.EntityType]string{
	core.GrassType: "🌿",
	core.RockType:  "🪨",
	core.Herbivore: "🐥",
	core.Predator:  "🐺",
}

func RenderMap(simulationMap *field.SimulationMap) string {
	var result strings.Builder

	for height := 0; height < simulationMap.Height(); height++ {
		for width := 0; width < simulationMap.Width(); width++ {
			position := core.Position{Width: width, Height: height}
			occupier, occupied := simulationMap.Get(position)

			if !occupied {
				result.WriteString(emptyCellSticker)
				continue
			}
			sticker, _ := entityStickers[occupier.Type()]

			result.WriteString(sticker)
		}

		if height < simulationMap.Height()-1 {
			result.WriteByte('\n')
		}
	}

	return result.String()
}
