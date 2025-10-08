package rover

// Rover is a struct that represents a rover on the Mars surface
type Rover struct {
	X, Y       int
	Direction  string
	MaxX, MaxY int
}

// direction is a slice of strings that represents the possible directions the rover can face
var direction = []string{"N", "E", "S", "W"}

// North, East, South, West are constants that represent the possible directions the rover can face
const (
	North = "N"
	East  = "E"
	South = "S"
	West  = "W"

	// Left, Right, Move are constants that represent the possible commands the rover can execute
	Left  = 'L'
	Right = 'R'
	Move  = 'M'
)

// rotate is a function that rotates the rover's direction based on the command
func rotate(current string, turn rune) string {
	index := 0
	for i, d := range direction {
		if d == current {
			index = i
			break
		}
	}
	if turn == Left {
		index = (index - 1 + len(direction)) % len(direction)
	} else {
		index = (index + 1) % len(direction)
	}
	return direction[index]
}

// move is a function that moves the rover based on the direction
func (r *Rover) move() {
	switch r.Direction {
	case North:
		if r.Y < r.MaxY {
			r.Y++
		}
	case East:
		if r.X < r.MaxX {
			r.X++
		}
	case South:
		if r.Y > 0 {
			r.Y--
		}
	case West:
		if r.X > 0 {
			r.X--
		}
	}
}

// Execute is a function that executes the commands on the rover
func (r *Rover) Execute(commands string) {
	for _, cmd := range commands {
		switch cmd {
		case Left, Right:
			r.Direction = rotate(r.Direction, cmd)
		case Move:
			r.move()
		}
	}
}
