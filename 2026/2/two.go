package two

import (
	"slices"

	"github.com/cdlewis/advent-of-code/2026/util"
	"github.com/cdlewis/advent-of-code/2026/util/aoc"
)

const _waypoints = "roygbv"

func Two() int {
	dists := map[byte][]util.Tuple[byte, int]{}
	for idx, i := range _waypoints {
		jdx := idx
		dist := 0
		for {
			jdx = (jdx + 1) % len(_waypoints)
			dist++

			dists[_waypoints[idx]] = append(
				dists[_waypoints[idx]],
				util.Tuple[byte, int]{Left: _waypoints[jdx], Right: dist},
			)

			if _waypoints[jdx] == _waypoints[idx] {
				break
			}
		}

		slices.SortFunc(dists[byte(i)], func(x, y util.Tuple[byte, int]) int {
			return y.Right - x.Right
		})
	}

	input := aoc.GetInput(2, false, "groovyyoyo")

	waypointCounts := map[byte]int{}
	for _, instruction := range input {
		waypointCounts[byte(instruction)]++
	}

	position := 0
	dist := 0

	for len(waypointCounts) > 0 {
		for _, candidates := range dists[byte(_waypoints[position])] {
			if waypointCounts[candidates.Left] == 0 {
				continue
			}
			dist += candidates.Right
			position = (position + candidates.Right) % len(_waypoints)

			waypointCounts[candidates.Left]--
			if waypointCounts[candidates.Left] == 0 {
				delete(waypointCounts, candidates.Left)
			}

			break
		}
	}

	return dist
}
