package three

import (
	"github.com/cdlewis/advent-of-code/2026/util/aoc"
	"github.com/cdlewis/advent-of-code/2026/util/grid"
)

const _map = `..#....
....#..
.#....#
...#...
#....#.
..#....
....#..`

func Three() int {
	input := aoc.GetInput(3, false, _map)

	gameMap := grid.ToByteGrid(input)
	result := 0

	for p := range gameMap.Points() {
		if gameMap.Get(p) != '#' {
			continue
		}

		for i := 1; i < min(len(gameMap), len(gameMap[0])); i++ {
			for j := 0; j < len(gameMap)-i; j++ {
				TR := grid.Point{p[0] + j, p[1] + i}
				BR := grid.Point{p[0] + i + j, p[1] + i - j}
				BL := grid.Point{p[0] + i, p[1] - j}

				if gameMap.GetOrElse(TR, '.') == '#' && gameMap.GetOrElse(BR, '.') == '#' && gameMap.GetOrElse(BL, '.') == '#' {
					result++
				}
			}
		}
	}

	return result
}
