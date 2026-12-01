package main

import (
	"fmt"
	"maps"
	"slices"
	"strconv"
	"strings"

	"github.com/cdlewis/advent-of-code/2026/util"
	"github.com/cdlewis/advent-of-code/2026/util/aoc"
)

const _testInput = `57
57
55
57
76
78
57
45
43
78
43
76
43
78
57
45
57
76
43
43
76`

func main() {
	input := aoc.GetInput(1, false, _testInput)
	freq := map[int]int{}
	lines := strings.Split(input, "\n")
	for _, line := range lines {
		lineInt, _ := strconv.Atoi(line)
		freq[lineInt]++
	}
	groups := util.Collect2(maps.All(freq))
	slices.SortFunc(groups, func(a, b util.Tuple[int, int]) int {
		return a.Right - b.Right
	})
	fmt.Println(groups[0].Left * groups[1].Left * groups[2].Left)
}
