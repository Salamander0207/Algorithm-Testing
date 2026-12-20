package main

import (
	aoc "aoc"
	dustyShed "aoc/y_2026/dustyShed"
	foggyForest "aoc/y_2026/foggyForest"
	fulminatingFarmland "aoc/y_2026/fulminatingFarmland"
	perilousPier "aoc/y_2026/perilousPier"
)

type registeredProblem struct {
	name   string
	solver aoc.ProblemSolver
}

// Add each solver package here to make it available in the CLI.
var registeredProblems = []registeredProblem{
	{name: "y_2026/foggyForest", solver: foggyForest.Solver{}},
	{name: "y_2026/fulminatingFarmland", solver: fulminatingFarmland.Solver{}},
	{name: "y_2026/dustyShed", solver: dustyShed.Solver{}},
	{name: "y_2026/perilousPier", solver: perilousPier.Solver{}},
}
