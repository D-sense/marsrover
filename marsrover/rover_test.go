package rover

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestRover_Execute(t *testing.T) {
	tests := []struct {
		name        string
		startX      int
		startY      int
		direction   string
		commands    string
		maxX, maxY  int
		expectedX   int
		expectedY   int
		expectedDir string
	}{
		{
			name:        "Rover 1 standard path",
			startX:      1,
			startY:      2,
			direction:   North,
			commands:    "LMLMLMLMM",
			maxX:        5,
			maxY:        5,
			expectedX:   1,
			expectedY:   3,
			expectedDir: North,
		},
		{
			name:        "Rover 2 standard path",
			startX:      3,
			startY:      3,
			direction:   East,
			commands:    "MMRMMRMRRM",
			maxX:        5,
			maxY:        5,
			expectedX:   5,
			expectedY:   1,
			expectedDir: East,
		},
		{
			name:        "Rover stays within plateau bounds",
			startX:      0,
			startY:      0,
			direction:   South,
			commands:    "MMMM",
			maxX:        5,
			maxY:        5,
			expectedX:   0,
			expectedY:   0,
			expectedDir: South,
		},
		{
			name:        "Rover moves around edges",
			startX:      5,
			startY:      5,
			direction:   North,
			commands:    "MMRMM",
			maxX:        5,
			maxY:        5,
			expectedX:   5,
			expectedY:   5,
			expectedDir: East,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rover := Rover{
				X: tt.startX, Y: tt.startY,
				Direction: tt.direction,
				MaxX:      tt.maxX, MaxY: tt.maxY,
			}

			rover.Execute(tt.commands)

			assert.Equal(t, tt.expectedX, rover.X, "X coordinate mismatch")
			assert.Equal(t, tt.expectedY, rover.Y, "Y coordinate mismatch")
			assert.Equal(t, string(tt.expectedDir), rover.Direction, "Direction mismatch")
		})
	}
}
