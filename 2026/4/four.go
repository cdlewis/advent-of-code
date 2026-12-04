package four

import (
	"math"
	"strings"

	"github.com/cdlewis/advent-of-code/2026/util/aoc"
)

func printBarcode(instruction string, length int) string {
	rawCode := strings.Repeat(instruction, length/len(instruction)+1)
	return rawCode[:length]
}

func firstWrongIndex(barcode string, target string) int {
	for i := range target {
		if target[i] == '?' || barcode[i] == target[i] {
			continue
		}

		return i
	}

	return -1
}

func Four() int {
	target := aoc.GetInput(4, false, `rro???g?g?????r???????g???yy?v?o???vb?g???y??v?or????r?o????????r??v?r`)
	target = strings.ReplaceAll(target, "\n", "")

	validChars := map[byte]struct{}{}
	for _, i := range target {
		if i == '?' {
			continue
		}
		validChars[byte(i)] = struct{}{}
	}

	for length := len(validChars); length <= len(target); length++ {
		candidate := []byte(strings.Repeat("-", length))

		for {
			barcode := printBarcode(string(candidate), len(target))
			i := firstWrongIndex(barcode, target)

			if i == -1 {
				return len(candidate)
			}

			if barcode[i] == '-' {
				candidate[i%len(candidate)] = target[i]
				continue
			}

			break
		}
	}

	return math.MaxInt
}
