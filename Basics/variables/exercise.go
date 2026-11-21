package main

import "fmt"

func main() {
	var favColor string = "blue"

	year, age := 2005, 21

	var (
		first = "K"
		last  = "R"
	)

	var ageInDays int
	ageInDays = age * 365

	fmt.Println("My favorite color is", favColor)
	fmt.Println("I was born in", year, "and my age is", age)
	fmt.Println("My first and last initias are", first, "and", last)
	fmt.Println("The number of days that I have lived are", ageInDays)

}
