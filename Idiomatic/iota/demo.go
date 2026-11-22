/*
	Summary:
	Create a calculator that can perform basic mathematical operation

	Requirements:
	-------------
	Mathematical operations must be defined as constants using iota
	Write a receiver function that performs the mathematical operation on two operands
	Operations required:
	- Add, Sbutract, Multiply, Divide
*/

package main

import "fmt"

const (
	Add = iota
	Subtract
	Multiply
	Divide
)

type Operation int

func (op Operation) calculate(lhs, rhs int) int {
	switch op {
	case Add:
		return lhs + rhs
	case Subtract:
		return lhs - rhs
	case Multiply:
		return lhs * rhs
	case Divide:
		return lhs / rhs
	}
	panic("unhandled operation")
}

func main() {
	add := Operation(Add)
	sub := Operation(Subtract)
	mul := Operation(Multiply)
	div := Operation(Divide)

	fmt.Println(add.calculate(2, 2))

	fmt.Println(sub.calculate(10, 3))

	fmt.Println(mul.calculate(3, 3))

	fmt.Println(div.calculate(100, 2))
}
