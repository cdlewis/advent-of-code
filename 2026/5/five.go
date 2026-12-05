package five

import (
	"fmt"
	"slices"
	"strconv"
	"strings"

	"github.com/cdlewis/advent-of-code/2026/util/aoc"
)

var cache = map[string]struct{}{}

func findCombinations(buttonOperations map[string]func(int) int, buttons []string, current int, results map[int]struct{}) {
	for button, operation := range buttonOperations {
		key := strconv.Itoa(current) + button
		if _, ok := cache[key]; ok {
			continue
		}
		cache[key] = struct{}{}

		newCurrent := operation(current)
		if newCurrent == 0 || newCurrent > 9999 {
			continue
		}

		results[newCurrent] = struct{}{}
		findCombinations(buttonOperations, append(slices.Clone(buttons), button), newCurrent, results)
	}
}

func Five() int {
	input := strings.Split(aoc.GetInput(5, false, `[9] [*9] [/2] [1->9] [oct] [bksp]`), " ")

	buttonOperations := map[string]func(int) int{}
	for _, button := range input {
		if len(button) == 3 {
			buttonOperations[button] = func(x int) int {
				if x == 0 {
					return int(button[1] - '0')
				}

				xStr := strconv.Itoa(x) + string(button[1])
				x, _ = strconv.Atoi(xStr)
				return x
			}
		} else if strings.HasPrefix(button, "[*") {
			buttonOperations[button] = func(x int) int {
				if x == 0 {
					return 0
				}

				return x * int(button[2]-'0')
			}
		} else if strings.HasPrefix(button, "[/") {
			buttonOperations[button] = func(x int) int {
				if x == 0 {
					return 0
				}

				return x / int(button[2]-'0')
			}
		} else if strings.Contains(button, "->") {
			buttonOperations[button] = func(x int) int {
				parts := strings.Split(button[1:len(button)-1], "->")
				xStr := strconv.Itoa(x)
				xStr = strings.ReplaceAll(xStr, parts[0], parts[1])
				x, _ = strconv.Atoi(xStr)

				return x
			}
		} else if button == "[oct]" {
			buttonOperations[button] = func(x int) int {
				if x == 0 {
					return 0
				}

				xStr := strconv.Itoa(x)
				xStr = strconv.FormatInt(int64(x), 8)
				newX, _ := strconv.ParseInt(xStr, 10, 64)
				xStr = strconv.Itoa(int(newX))
				x, _ = strconv.Atoi(xStr)
				return int(x)
			}
		} else if button == "[bksp]" {
			buttonOperations[button] = func(x int) int {
				if x == 0 {
					return 0
				}

				xStr := strconv.Itoa(x)
				xStr = xStr[:len(xStr)-1]
				x, _ = strconv.Atoi(xStr)
				return x
			}
		} else {
			panic(fmt.Sprintf("Unknown button: %v", button))
		}
	}

	results := map[int]struct{}{}
	findCombinations(buttonOperations, []string{}, 0, results)

	result := 0
	for i := range results {
		result += i
	}

	return result
}
