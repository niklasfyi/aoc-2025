package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

// isDoubledSequence checks if n is made of a digit sequence repeated twice
// e.g., 55 (5+5), 6464 (64+64), 123123 (123+123)
func isDoubledSequence(n int64) bool {
	s := strconv.FormatInt(n, 10)
	if len(s)%2 != 0 {
		return false
	}
	mid := len(s) / 2
	return s[:mid] == s[mid:]
}

// generateCandidates generates all doubled-sequence numbers within [start, end]
// by iterating only the base numbers and constructing candidates directly
func generateCandidates(start, end int64) []int64 {
	var candidates []int64

	// Determine the digit lengths we need to consider
	// A doubled-sequence of total length 2k has base length k
	startLen := len(strconv.FormatInt(start, 10))
	endLen := len(strconv.FormatInt(end, 10))

	// For each possible total length (must be even)
	for totalLen := startLen; totalLen <= endLen; totalLen++ {
		if totalLen%2 != 0 {
			continue
		}
		baseLen := totalLen / 2

		// Base ranges from 10^(baseLen-1) to 10^baseLen - 1
		// For baseLen=1: 1-9, baseLen=2: 10-99, etc.
		var baseStart, baseEnd int64
		if baseLen == 1 {
			baseStart = 1
			baseEnd = 9
		} else {
			baseStart = int64(1)
			for i := 1; i < baseLen; i++ {
				baseStart *= 10
			}
			baseEnd = baseStart*10 - 1
		}

		// Generate each candidate by doubling the base string
		for base := baseStart; base <= baseEnd; base++ {
			baseStr := strconv.FormatInt(base, 10)
			candidateStr := baseStr + baseStr
			candidate, _ := strconv.ParseInt(candidateStr, 10, 64)

			if candidate >= start && candidate <= end {
				candidates = append(candidates, candidate)
			}
		}
	}

	return candidates
}

func main() {
	scanner := bufio.NewScanner(os.Stdin)
	scanner.Scan()
	line := strings.TrimSpace(scanner.Text())

	var total int64 = 0

	ranges := strings.Split(line, ",")
	for _, r := range ranges {
		r = strings.TrimSpace(r)
		if r == "" {
			continue
		}
		parts := strings.Split(r, "-")
		start, _ := strconv.ParseInt(parts[0], 10, 64)
		end, _ := strconv.ParseInt(parts[1], 10, 64)

		candidates := generateCandidates(start, end)
		for _, c := range candidates {
			total += c
		}
	}

	fmt.Println(total)
}
