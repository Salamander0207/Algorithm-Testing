package main

import (
	aoc "aoc"
	dustyShed "aoc/y_2026/dustyShed"
	fulminatingFarmland "aoc/y_2026/fulminatingFarmland"
)

type registeredProblem struct {
	name   string
	solver aoc.ProblemSolver
}

// Add each solver package here to make it available in the CLI.
var registeredProblems = []registeredProblem{
	{name: "y_2026/dustyShed", solver: dustyShed.Solver{}},
	{name: "y_2026/fulminatingFarmland", solver: fulminatingFarmland.Solver{}},
}
