package dustyShed

import (
	"slices"
	"strconv"
)

func parse(lines []string) []int {
	data := make([]int, len(lines))
	for i, line := range lines {
		data[i], _ = strconv.Atoi(line)
	}
	return data
}

type Entry struct {
	k int
	v int
}

func createFreqList(data []int) []Entry {
	freqMap := make(map[int]int)
	for _, v := range data {
		freqMap[v]++
	}
	freqList := make([]Entry, 0, len(freqMap))
	for k, v := range freqMap {
		freqList = append(freqList, Entry{k: k, v: v})
	}

	slices.SortFunc(freqList, func(a, b Entry) int {
		return b.v - a.v
	})
	return freqList
}

type Solver struct{}

func (Solver) Part1(lines []string) (any, error) {
	data := parse(lines)

	freqList := createFreqList(data)
	topFreqs := freqList[:3]
	return int64(topFreqs[0].k) * int64(topFreqs[1].k) * int64(topFreqs[2].k), nil
}

func (Solver) Part2(lines []string) (any, error) {
	data := parse(lines)

	freqList := createFreqList(data)
	bottomFreqs := freqList[len(freqList)-3:]
	return int64(bottomFreqs[0].k) * int64(bottomFreqs[1].k) * int64(bottomFreqs[2].k), nil
}
