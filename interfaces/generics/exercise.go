package main

import (
	"fmt"

	"golang.org/x/exp/constraints"
)

type Distance int32
type Velocity float64

type Number interface {
	constraints.Float | constraints.Integer
}

func clamp[T Number](value, min, max T) T {
	if value > max {
		return max
	} else if value < min {
		return min
	} else {
		return value
	}
}

func main() {
	fmt.Println("Clamp")
}
