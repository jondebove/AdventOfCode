package main

import (
	"fmt"
	"io"
	"maps"
	"slices"
)

func main() {
	ans1 := 0
	ans2 := 0

	counts := make(map[int]int)
	for {
		id := 0
		_, err := fmt.Scan(&id)
		if err == io.EOF {
			break
		} else if err != nil {
			panic(err)
		}
		counts[id]++
	}

	ids := slices.SortedFunc(maps.Keys(counts), func(a, b int) int {
		return counts[a] - counts[b]
	})
	ans1 = ids[len(ids)-1] * ids[len(ids)-2] * ids[len(ids)-3]
	ans2 = ids[0] * ids[1] * ids[2]

	fmt.Println(ans1, ans2)
}
