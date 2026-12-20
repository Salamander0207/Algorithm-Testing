package perilousPier

import (
	"strings"
)

const ANY_CHAR rune = '?'
const PLACEHOLDER_CHAR rune = '#'

func uniqueChars(s string) map[rune]struct{} {
	chars := make(map[rune]struct{})
	for _, ch := range s {
		if ch == ANY_CHAR {
			continue
		}
		chars[ch] = struct{}{}
	}
	return chars
}

func findMinimumInstructionStr(s string) string {
	uniqCharsLen := len(uniqueChars(s))
	// Base condition: Empty barcode (eg: '???'), so just 1 char works to match it.
	if uniqCharsLen == 0 {
		return string(PLACEHOLDER_CHAR)
	}

	type CharPos struct {
		char rune
		pos  int
	}

	// Compute and save only the readable barcode positions, as we only to check for
	// those to get a match in trial loops below.
	charPositions := make([]CharPos, 0, uniqCharsLen)
	for i, ch := range s {
		if ch == ANY_CHAR {
			continue
		}
		charPositions = append(charPositions, CharPos{char: ch, pos: i})
	}

	ins := make([]rune, uniqCharsLen)
	// Try instruction sets until we hit a match. At each new trial loop we increase the
	// instruction set size by 1 and try if it fits for all 'CharPos' barcode elements.
	for {
		isCompleteInstruction := true
		for _, cp := range charPositions {
			j := cp.pos % len(ins)
			if ins[j] == 0 {
				ins[j] = cp.char
			} else if ins[j] != cp.char {
				isCompleteInstruction = false
				break
			}
		}

		if isCompleteInstruction {
			break
		} else {
			// Empty the instruction set (+1 extra space), for the next trial loop.
			for j := range ins {
				ins[j] = 0
			}
			ins = append(ins, 0)
		}
	}

	// Fill in any still reamining blanks.
	for j := range ins {
		if ins[j] == 0 {
			ins[j] = PLACEHOLDER_CHAR
		}
	}

	return string(ins)
}

type Solver struct{}

func (s Solver) Part1(lines []string) any {
	total := 0
	for _, line := range lines {
		instruction := findMinimumInstructionStr(line)
		total += len(instruction)
	}
	return total
}

func (s Solver) Part2(lines []string) any {
	line := strings.Join(lines, "")
	instruction := findMinimumInstructionStr(line)
	return len(instruction)
}
