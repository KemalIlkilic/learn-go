package main

import "fmt"

func main() {
	var sliceOne = []int{10,20,30}
	// 3
	fmt.Println(len(sliceOne))


	var sliceTwo[]int
	sliceTwo = append(sliceTwo, 10)
	// [10]
	fmt.Println(sliceTwo)


	sliceThree := []int{1,2,3}
	// [1,2,3]
	fmt.Println(sliceThree)

	sliceFour := []int{4,5}
	sliceThree = append(sliceThree, sliceFour...)
	// [1,2,3,4,5]
	fmt.Println(sliceThree)
	
	makeSlice := make([]int,3)
	fmt.Println(len(makeSlice))
	fmt.Println(makeSlice)

	data := []int{2, 4, 6, 8}
	fmt.Println(data)


	// When you take a slice from a slice, you are not making a copy of the data.
    // Instead, you now have two variables that are sharing memory. This means that changes to an
    // element in a slice affect all slices that share that element.
	x := []string{"a", "b", "c", "d"}
	y := x[:2]
	z := x[1:]
	d := x[1:3]
	e := x[:]
	fmt.Println("x:", x)
	fmt.Println("y:", y)
	fmt.Println("z:", z)
	fmt.Println("d:", d)
	fmt.Println("e:", e)

	// If you need to create a slice that’s independent of the original, use the built-in copy function
	newSlice := []int{1,2,3,4}
	newYSlice := make([]int,4)
	num := copy(newYSlice,newSlice)
	fmt.Println(newYSlice,num)
	
}
