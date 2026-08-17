package main

import "fmt"

func main() {
	// This repo will serve as test ground
	// for my ai code reviewer tool (codebolt)
	fmt.Println("Hello, World!")

	// Calling buggy functions
	fmt.Println("Division Result:", Divide(10, 2))
	fmt.Println("Addition Result:", Add(5, 3))

	// Data race example
	ProcessData([]int{1, 2, 3, 4, 5})

	// Non-ASCII string reversal bug
	fmt.Println("Reversed:", ReverseString("Hello 世界"))
}
