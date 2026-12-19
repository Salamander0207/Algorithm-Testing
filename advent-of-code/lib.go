// Package aoc provides helpers for reading Advent of Code inputs and running
// the two parts of a problem.
package aoc

import (
	"fmt"
	"io"
	"os"
	"strings"
)

// ProblemSolver describes the two solutions for an Advent of Code problem.
// CLI-discovered solver packages expose a zero-value type named Solver that
// implements this interface.
type ProblemSolver interface {
	Part1([]string) (any, error)
	Part2([]string) (any, error)
}

// ReadLines reads a text file as lines, handling both Unix and Windows line
// endings. A trailing newline does not add an extra empty line.
func ReadLines(path string) ([]string, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read input %q: %w", path, err)
	}
	if len(data) == 0 {
		return []string{}, nil
	}

	lines := strings.Split(string(data), "\n")
	if lines[len(lines)-1] == "" {
		lines = lines[:len(lines)-1]
	}
	for i := range lines {
		lines[i] = strings.TrimSuffix(lines[i], "\r")
	}
	return lines, nil
}

// Run reads each part's input file, runs the solver, and writes both results.
func Run(
	name string,
	part1Path string,
	part2Path string,
	problem ProblemSolver,
	out io.Writer,
) error {
	if out == nil {
		return fmt.Errorf("output writer is nil")
	}
	if problem == nil {
		return fmt.Errorf("problem is nil")
	}

	part1Lines, err := ReadLines(part1Path)
	if err != nil {
		return fmt.Errorf("read %s part 1 input: %w", name, err)
	}
	part1Output, err := problem.Part1(part1Lines)
	if err != nil {
		return fmt.Errorf("run %s part 1: %w", name, err)
	}
	if _, err := fmt.Fprintf(out, "%s Part 1: %v\n", name, part1Output); err != nil {
		return fmt.Errorf("write %s part 1 result: %w", name, err)
	}

	part2Lines, err := ReadLines(part2Path)
	if err != nil {
		return fmt.Errorf("read %s part 2 input: %w", name, err)
	}
	part2Output, err := problem.Part2(part2Lines)
	if err != nil {
		return fmt.Errorf("run %s part 2: %w", name, err)
	}
	if _, err := fmt.Fprintf(out, "%s Part 2: %v\n", name, part2Output); err != nil {
		return fmt.Errorf("write %s part 2 result: %w", name, err)
	}
	return nil
}
