package main

import "fmt"

func main() {
	a := "Hello"
	fmt.Println(a)
	x := 5
	fmt.Println(x)
	b, y := 10, "hello"
	fmt.Println(b)
	fmt.Println(y)

	// It is not like Java or Javascript
	// Constants in Go are a way to give names to literals. There is no way
    // in Go to declare that a variable is immutable.
	const pi = 3.14
	fmt.Println(pi)
}