package foggyforest

import (
	"iter"
	"slices"
)

// ============================== Vec (Position) ==============================

type Vec struct{ x, y int }

func (v Vec) add(other Vec) Vec {
	return Vec{x: v.x + other.x, y: v.y + other.y}
}

func (v Vec) distanceBw(other Vec) Vec {
	return Vec{x: v.x - other.x, y: v.y - other.y}
}

func (v Vec) addX(dx int) Vec {
	return v.add(Vec{x: dx, y: 0})
}

func (v Vec) rotate90deg() Vec {
	return Vec{x: -v.y, y: v.x}
}

// ============================== Set ==============================

type Set[T comparable] struct {
	m map[T]struct{}
}

func newSet[T comparable]() Set[T] {
	return Set[T]{m: make(map[T]struct{})}
}

func (s *Set[T]) len() int {
	return len(s.m)
}

func (s *Set[T]) add(item T) {
	s.m[item] = struct{}{}
}

func (s *Set[T]) has(item T) bool {
	_, ok := s.m[item]
	return ok
}

func (s Set[T]) all() iter.Seq[T] {
	return func(yield func(T) bool) {
		for item := range s.m {
			if !yield(item) {
				return
			}
		}
	}
}

// ============================== Utilities ==============================

func parse(lines []string) [][]byte {
	grid := make([][]byte, len(lines))
	for i, line := range lines {
		grid[i] = make([]byte, len(line))
		for j, char := range line {
			grid[i][j] = byte(char)
		}
	}
	return grid
}

func findTrees(grid [][]byte) Set[Vec] {
	m, n := len(grid), len(grid[0])
	trees := newSet[Vec]()
	for i := 0; i < m; i++ {
		for j := 0; j < n; j++ {
			if grid[i][j] == '#' {
				trees.add(Vec{x: i, y: j})
			}
		}
	}
	return trees
}

func compareVec(a, b Vec) int {
	if a.x != b.x {
		return a.x - b.x
	}
	return a.y - b.y
}

// ============================== Solver ==============================

type Solver struct{}

func (Solver) Part1(lines []string) any {
	grid := parse(lines)

	treeLookup := findTrees(grid)
	perRowTreePos := make([][]Vec, len(grid))
	for treePos := range treeLookup.all() {
		perRowTreePos[treePos.x] = append(perRowTreePos[treePos.x], treePos)
	}
	// Set iteration is unordered, so sort each row before using point pairs.
	for i := range perRowTreePos {
		slices.SortFunc(perRowTreePos[i], compareVec)
	}

	treeSquaresCount := 0
	for _, rowTreePos := range perRowTreePos {
		for a := 0; a < len(rowTreePos); a++ {
			for b := a + 1; b < len(rowTreePos); b++ {
				p1, p2 := rowTreePos[a], rowTreePos[b]
				dist := p2.y - p1.y

				p3, p4 := p1.addX(dist), p2.addX(dist)
				if treeLookup.has(p3) && treeLookup.has(p4) {
					treeSquaresCount += 1
				}
			}
		}
	}

	return treeSquaresCount
}

func (Solver) Part2(lines []string) any {
	grid := parse(lines)

	treeLookup := findTrees(grid)
	trees := slices.Collect(treeLookup.all())

	treeSquares := newSet[[4]Vec]()

	// Check both sides of each point pair and deduplicate squares by their vertices.
	for a := 0; a < len(trees); a++ {
		for b := a + 1; b < len(trees); b++ {
			p1, p2 := trees[a], trees[b]
			side := p2.distanceBw(p1)

			offset := side.rotate90deg()
			p3 := p2.add(offset)
			p4 := p1.add(offset)
			if treeLookup.has(p3) && treeLookup.has(p4) {
				// Create a canonical square (sorted points)
				squarePoints := [4]Vec{p1, p2, p3, p4}
				slices.SortFunc(squarePoints[:], compareVec)
				treeSquares.add(squarePoints)
			}
		}
	}

	return treeSquares.len()
}
