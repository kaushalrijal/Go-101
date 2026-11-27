// -- Summary:
// Create a program to calculate the area and perimeter
// of a rectangle.

// -- Requirements:
// * Create a rectangle structure containing a length and width field
// * Using functions, calculate the area and perimeter of a rectangle,
// - Print the results to the terminal
// - The functions must use the rectangle structure as the function parameter
// * After performing the above requirements, double the size
// 	of the existing rectangle and repeat the calculations
// 	- Print the new results to the terminal

// -- Notes:
// * The area of a rectanlge is length*width
// * The perimeter of a rectangle is the sum of the length of all sides

package main

import "fmt"

type Rectangle struct {
	length, width int
}

func area(r Rectangle) int {
	return r.length * r.width
}

func perimeter(r Rectangle) int {
	return 2 * (r.length + r.width)
}

func main() {
	rect := Rectangle{4, 3}
	fmt.Println(rect)

	fmt.Println("The area of rectangle with length", rect.length, "and breadth", rect.width, "is", area(rect), "and its perimeter is", perimeter(rect))

	rect.length *= 2
	rect.width *= 2
	fmt.Println("The area of rectangle with length", rect.length, "and breadth", rect.width, "is", area(rect), "and its perimeter is", perimeter(rect))
}
