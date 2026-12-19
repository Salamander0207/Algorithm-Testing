// Package aoc provides helpers for reading Advent of Code inputs and running
// the two parts of a problem.
package aoc

import (
	"fmt"
	"io"
	"os"
	"strings"
	"time"
)

// SolveFunc is the function signature used to solve one problem part.
type SolveFunc = func([]string) (any, error)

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
	problemSolver ProblemSolver,
	out io.Writer,
) error {
	if out == nil {
		return fmt.Errorf("output writer is nil")
	}
	if problemSolver == nil {
		return fmt.Errorf("problem is nil")
	}

	if err := runPart(name, 1, part1Path, problemSolver.Part1, out); err != nil {
		return err
	}
	return runPart(name, 2, part2Path, problemSolver.Part2, out)
}

func runPart(name string, part int, path string, solve SolveFunc, out io.Writer) error {
	lines, err := ReadLines(path)
	if err != nil {
		return fmt.Errorf("read %s part %d input: %w", name, part, err)
	}

	started := time.Now()
	output, err := solve(lines)
	runtime := time.Since(started)
	if err != nil {
		return fmt.Errorf("run %s part %d (runtime %s): %w", name, part, runtime, err)
	}
	if _, err := fmt.Fprintf(out, "%s Part %d: %v (runtime: %s)\n", name, part, output, runtime); err != nil {
		return fmt.Errorf("write %s part %d result: %w", name, part, err)
	}

	return nil
}
