package main

import (
	"fmt"
	"io"
)

type button func(x int) int

func dfs1(x, lvl int, bs []button, ans map[int]bool) {
	if lvl > 3 {
		return
	}
	ans[x] = true
	for _, b := range bs {
		dfs1(b(x), lvl+1, bs, ans)
	}
}

func dfs2(x, lvl int, bs []button, ans map[int]bool) {
	if x > 9999 || ans[x] {
		return
	}
	ans[x] = true
	for _, b := range bs {
		dfs2(b(x), 0, bs, ans)
	}
}

func f(dfs func(x, lvl int, bs []button, ans map[int]bool), bs []button) int {
	ans := make(map[int]bool)
	dfs(0, 0, bs, ans)
	sum := 0
	for k := range ans {
		sum += k
	}
	return sum
}

func main() {
	ans1 := 0
	ans2 := 0

	bs := []button{}
	for {
		s := ""
		_, err := fmt.Scan(&s)
		if err == io.EOF {
			break
		} else if err != nil {
			panic(err)
		}

		var d1, d2 int
		_, err = fmt.Sscanf(s, "[%d]", &d1)
		if err == nil {
			bs = append(bs, func(x int) int { return x*10 + d1 })
			continue
		}
		_, err = fmt.Sscanf(s, "[*%d]", &d1)
		if err == nil {
			bs = append(bs, func(x int) int { return x * d1 })
			continue
		}
		_, err = fmt.Sscanf(s, "[/%d]", &d1)
		if err == nil {
			bs = append(bs, func(x int) int { return x / d1 })
			continue
		}
		_, err = fmt.Sscanf(s, "[%d->%d]", &d1, &d2)
		if err == nil {
			bs = append(bs, func(x int) int {
				y := x
				d := 1
				for ok := true; ok; ok = x != 0 {
					if x%10 == d1 {
						y += (d2 - d1) * d
					}
					x /= 10
					d *= 10
				}
				return y
			})
			continue
		}
		if s == "[oct]" {
			bs = append(bs, func(x int) int {
				y := 0
				for d := 1; x != 0; x /= 8 {
					y += (x % 8) * d
					d *= 10
				}
				return y
			})
		} else if s == "[bksp]" {
			bs = append(bs, func(x int) int { return x / 10 })
		} else {
			panic(s)
		}
	}

	ans1 = f(dfs1, bs)
	ans2 = f(dfs2, bs)

	fmt.Println(ans1, ans2)
}
