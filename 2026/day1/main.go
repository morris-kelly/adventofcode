package main

import (
	"fmt"
	"maps"
	"os"
	"slices"
	"strconv"
	"strings"
)

type solution string

const biggest solution = "biggest"
const smallest solution = "smallest"

func main() {
	day1(biggest)
	day1(smallest)
}

func day1(solution solution) {
	// read input.txt file
	f, err := os.ReadFile("input.txt")
	if err != nil {
		panic(err)
	}

	iter := strings.SplitSeq(string(f), "\n")

	counts := make(map[int]int)

	for str := range iter {
		if str == "" {
			continue
		}
		num, err := strconv.Atoi(str)
		if err != nil {
			panic(err)
		}
		counts[num]++
	}

	values := slices.Collect(maps.Values(counts))
	slices.Sort(values)

	if solution == smallest {
		slices.Reverse(values)
	}

	top3 := values[len(values)-3:]

	top3keys := make([]int, 0)

	for _, top := range top3 {
		// read the counts and find the key that matches the value
		for k, v := range counts {
			if v == top && !slices.Contains(top3keys, k) {
				top3keys = append(top3keys, k)
				break
			}
		}

	}
	fmt.Fprintln(os.Stdout, solution, top3keys[0]*top3keys[1]*top3keys[2])
}
