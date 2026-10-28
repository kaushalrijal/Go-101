// -- Summary:
// Create a program that cna perform dice rolls using various configurations
// of number of dice, number of rolls, and number of sides on the dice.
// The program should report the results as detailed in the Requirements

package main

import (
	"fmt"
	"math/rand"
	"time"
)

func roll(sides int) int {
	return rand.Intn(sides) + 1
}

func main() {
	rand.New(rand.NewSource(time.Now().UnixNano()))

	dice, sides := 2, 12
	rolls := 2

	for r := 1; r <= rolls; r++ {
		sum := 0
		for d := 1; d <= dice; d++ {
			rolled := roll(sides)
			sum += rolled
			fmt.Println("Roll #", r, ", die #", d, ":", rolled)
		}

		fmt.Println("Total rolled:", sum)
		switch sum := sum; {
		case sum == 2 && dice == 2:
			fmt.Println("Snake Eyes")
		case sum == 7:
			fmt.Println("Lucky Seven!")
		case sum%2 == 0:
			fmt.Println("Even")
		case sum%2 == 1:
			fmt.Println("Odd")

		}
	}

}
