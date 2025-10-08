package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

var direction = []string{"N", "E", "S", "W"}

func rotate(current string, turn rune) string {
	index := 0
	for i, d := range direction {
		if d == current {
			index = i
			break
		}
	}
	if turn == 'L' {
		index = (index - 1 + len(direction)) % len(direction)
	} else {
		index = (index + 1) % len(direction)
	}
	return direction[index]
}

func move(x, y int, direction string, maxX, maxY int) (int, int) {
	switch direction {
	case "N":
		y = (y + 1) % maxY
	case "E":
		x = (x + 1) % maxX
	case "S":
		y = (y - 1 + maxY) % maxY
	case "W":
		x = (x - 1 + maxX) % maxX
	}
	return x, y
}

func main() {
	reader := bufio.NewReader(os.Stdin)

	// Read plateau size
	var maxX, maxY int
	fmt.Scanf("%d %d", &maxX, &maxY)

	for {
		line, err := reader.ReadString('\n')
		if err != nil {
			break
		}
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}

		// Read rover position
		var x, y int
		var dir string
		fmt.Sscanf(line, "%d %d %s", &x, &y, &dir)

		// Read commands
		commands, _ := reader.ReadString('\n')
		commands = strings.TrimSpace(commands)

		// Execute each command
		for _, cmd := range commands {
			switch cmd {
			case 'L', 'R':
				dir = rotate(dir, cmd)
			case 'M':
				x, y = move(x, y, dir, maxX, maxY)
			}
		}

		fmt.Printf("%d %d %s\n", x, y, dir)
	}
}
