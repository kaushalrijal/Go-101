package main

import "fmt"

func greetPerson(name string) {
	fmt.Println("Namaste", name)
}

func message() string {
	return "Bhaisiko tauko ho"
}

func addThree(a, b, c int) int {
	return a + b + c
}

func number() int {
	return 69
}

func twoNumbers() (int, int) {
	return 67, 69
}

func main() {

	greetPerson("Kaushal")

	fmt.Println("The message is", message())

	sum := addThree(1, 2, 3)
	fmt.Println("The sum is", sum)

	a, b := twoNumbers()
	anotherSum := addThree(number(), a, b)
	fmt.Println(anotherSum)

}
