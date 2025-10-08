package main

import (
	"bufio"
	"fmt"
	rover "nando/marsrover"
	"os"
	"strings"
)

func main() {
	reader := bufio.NewReader(os.Stdin)

	// Read first line of input, which is the plateau size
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

		// Read second line of input, which is the rover position
		var x, y int
		var dir rune
		fmt.Sscanf(line, "%d %d %s", &x, &y, &dir)

		// Read third line of input, which is the commands
		commands, _ := reader.ReadString('\n')
		commands = strings.TrimSpace(commands)

		// Execute this rover's commands
		rover := rover.Rover{X: x, Y: y, Direction: string(dir), MaxX: maxX, MaxY: maxY}
		rover.Execute(commands)

		fmt.Printf("%d %d %s\n", rover.X, rover.Y, rover.Direction)
	}
}
