package main

import (
	"fmt"
)

func main() {
	ans1 := 0
	ans2 := 0

	fwd := "roygbv"
	bwd := [256]int{}
	for i := range bwd {
		bwd[i] = -1
	}
	for i, v := range fwd {
		bwd[v] = i
	}
	cnt := [256]int{}

	var cmd string
	_, err := fmt.Scan(&cmd)
	if err != nil {
		panic(err)
	}

	// Part 1
	for _, b := range cmd {
		delta := bwd[b] - ans1%len(fwd)
		if delta <= 0 {
			delta += len(fwd)
		}
		ans1 += delta

		cnt[b]++
	}

	// Part 2
	for _, b := range fwd {
		ans2 += cnt[b] * 6
	}
	ans2 -= 6
	for i := 1; i < len(fwd); i++ {
		if cnt[fwd[i]] > 0 {
			ans2 += i
			break
		}
	}

	fmt.Println(ans1, ans2)
}
