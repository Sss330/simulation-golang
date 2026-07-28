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

			pos := core.Position{Height: height, Width: width}

			ocp, ex := simulationMap.Get(pos)

			if !ex {
				result.WriteString(emptyCellSticker)
				continue
			}

			sticker, exists := entityStickers[ocp.Type()]

			if !exists {
				sticker = "❓"
			}

			result.WriteString(sticker)
		}
		result.WriteByte('\n')
	}

	return result.String()
}
