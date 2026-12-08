package main

import "fmt"

func f1() {
	fmt.Println("one")
}

func f2() {
	fmt.Println("two")
}

func f3() {
	fmt.Println("three")
}

func main() {
	fmt.Println("begin")

	defer f1()
	defer f2()
	defer f3()

	fmt.Println("end")
}
