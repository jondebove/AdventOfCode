package main

import (
	"bytes"
	"fmt"
	"io"
	"os"
)

func main() {
	ans1 := 0
	ans2 := 0

	grid, err := io.ReadAll(os.Stdin)
	if err != nil {
		panic(err)
	}

	ncol := bytes.IndexByte(grid, '\n')
	nrow := len(grid) / (ncol + 1)

	for i := 0; i < nrow; i++ {
		for j := 0; j < ncol; j++ {
			if grid[j+(ncol+1)*i] != '#' {
				continue
			}
			for k := 1; i+k < nrow && j+k < ncol; k++ {
				if grid[(j+k)+(ncol+1)*i] == '#' &&
					grid[j+(ncol+1)*(i+k)] == '#' &&
					grid[(j+k)+(ncol+1)*(i+k)] == '#' {
					ans1++
					ans2++
				}
			}
			for k := 1; j+k < ncol; k++ {
				for l := 1; i+l+k < nrow && j-l >= 0; l++ {
					if grid[(j+k)+(ncol+1)*(i+l)] == '#' &&
						grid[(j-l)+(ncol+1)*(i+k)] == '#' &&
						grid[(j+k-l)+(ncol+1)*(i+l+k)] == '#' {
						ans2++
					}
				}
			}
		}
	}

	fmt.Println(ans1, ans2)
}
