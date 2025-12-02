package main

import (
	"fmt"
	"strconv"
	"strings"
)

func main() {
	var line string

	_, _ = fmt.Scanln(&line)

	var totalPart1 int64 = 0
	var totalPart2 int64 = 0

	ranges := strings.Split(line, ",")
	for _, r := range ranges {
		r = strings.TrimSpace(r)
		if r == "" {
			continue
		}
		parts := strings.Split(r, "-")
		start, _ := strconv.ParseInt(parts[0], 10, 64)
		end, _ := strconv.ParseInt(parts[1], 10, 64)

		for n := start; n <= end; n++ {
			var s = strconv.FormatInt(n, 10)
			if len(s)%2 == 0 && s[:len(s)/2] == s[len(s)/2:] {
				totalPart1 += n
			}

		for i, j := 1, 0; i <= len(s)/2; i++ {
				if len(s)%i != 0 { continue }
				for j = 0; j < len(s) && s[j:j+i] == s[:i]; j += i { }
				if j == len(s) {
					totalPart2 += n
					break
				}
			}
		}
	}

	fmt.Println("Part 1:", totalPart1)
	fmt.Println("Part 2:", totalPart2)
}
