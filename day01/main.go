package main

import (
	"fmt"
	"os"
	"sort"
	"strconv"
	"strings"
)

func main() {
	data, err := os.ReadFile("day01/input.txt")
	if err != nil {
		panic(err)
	}
	counts := make(map[int]int)
	for line := range strings.SplitSeq(strings.TrimSpace(string(data)), "\n") {
		key, err := strconv.Atoi(strings.TrimSpace(line)) // convert Ascii to int
		if err != nil {
			panic(err)
		}
		counts[key]++ // increment count for this id
	}

	type pair struct {
		id    int
		count int
	}
	pairs := make([]pair, 0, len(counts))
	for key, count := range counts {
		pairs = append(pairs, pair{id: key, count: count})
	}
	sort.Slice(pairs, func(i, j int) bool {
		return pairs[i].count > pairs[j].count
	})

	top3mult := pairs[0].id * pairs[1].id * pairs[2].id
	fmt.Println("Top 3:", pairs[0], pairs[1], pairs[2])
	fmt.Println("Answer:", top3mult)

	low3mult := pairs[len(pairs)-1].id * pairs[len(pairs)-2].id * pairs[len(pairs)-3].id
	fmt.Println("Lowest 3:", pairs[len(pairs)-1], pairs[len(pairs)-2], pairs[len(pairs)-3])
	fmt.Println("Answer:", low3mult)
}
