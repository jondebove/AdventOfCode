package main

import (
	"fmt"
	"io"
)

func f(s []byte) int {
	t := make([]byte, len(s))
	for n := 1; n <= len(s); n++ {
		t = t[:n]
		copy(t, s)
		for i, b := range s {
			if b == '?' {
			} else if t[i%n] == '?' {
				t[i%n] = b
			} else if t[i%n] != b {
				goto next
			}
		}
		return n
	next:
	}
	return 0
}

func main() {
	ans1 := 0
	ans2 := 0

	var s2 []byte
	for {
		var s1 []byte
		_, err := fmt.Scan(&s1)
		if err == io.EOF {
			break
		} else if err != nil {
			panic(err)
		}
		ans1 += f(s1)
		s2 = append(s2, s1...)
	}
	ans2 += f(s2)

	fmt.Println(ans1, ans2)
}
