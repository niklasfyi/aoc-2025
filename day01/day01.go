package main

import "fmt"

func main() {
	var pos, endOfRotationCount, rotationCount = 50, 0, 0
	for {
		var times, step = 0, 1
		var dir byte
		if _, err := fmt.Scanf("%c%d", &dir, &times); err != nil {
			break
		}
		for range times {
			if dir == 'L' {
				step = 99
			}
			pos = (pos + step) % 100
			if pos == 0 {
				rotationCount++
			}
		}
		if pos == 0 {
			endOfRotationCount++
		}
	}
	fmt.Printf("Password %d\nActual Password %d\n", endOfRotationCount, rotationCount)
}
