package fulminatingFarmland

import "strings"

const WAYPOINTS_REPEAT_PATTERN string = "roygbv"

var WAYPOINTS_REPEAT_LEN = len(WAYPOINTS_REPEAT_PATTERN)
var WAYPOINT_INDEXES = make(map[byte]int)

func init() {
	for i := 0; i < WAYPOINTS_REPEAT_LEN; i++ {
		WAYPOINT_INDEXES[WAYPOINTS_REPEAT_PATTERN[i]] = i
	}
}

func followInstructions(instructions string) (pos int) {
	for _, instruction := range instructions {
		nextWaypointIdx := WAYPOINT_INDEXES[byte(instruction)]
		dist := nextWaypointIdx - (pos % WAYPOINTS_REPEAT_LEN)
		if dist <= 0 {
			dist += WAYPOINTS_REPEAT_LEN
		}

		pos += dist
	}
	return pos
}

type Solver struct{}

func (Solver) Part1(lines []string) (any, error) {
	instructions := lines[0]

	pos := followInstructions(instructions)
	return pos, nil
}

func (Solver) Part2(lines []string) (any, error) {
	instructions := lines[0]

	instructionFreqs := make(map[rune]int)
	for _, instruction := range instructions {
		instructionFreqs[instruction]++
	}

	// Find the instruction furthest to `currentChar` at each stage and add them to the
	// new running instruction set.
	//
	// Start from taking the `currentChar` directly as the furthest (='r'), and going backwards at
	// each step then to get the next furthest (ie. if there is any `instructionFreqs` for that char).
	currentChar := 'r'
	var sb strings.Builder
	for i := 0; i < WAYPOINTS_REPEAT_LEN; i++ {
		// Write the current char its frequency times to the new instruction set.
		sb.WriteString(strings.Repeat(string(currentChar), instructionFreqs[currentChar]))

		// Go to previous char in the WAYPOINTS PATTERN
		currIdx := WAYPOINT_INDEXES[byte(currentChar)]
		prevIdx := (currIdx - 1 + WAYPOINTS_REPEAT_LEN) % WAYPOINTS_REPEAT_LEN
		currentChar = rune(WAYPOINTS_REPEAT_PATTERN[prevIdx])
	}

	pos := followInstructions(sb.String())
	return pos, nil
}
