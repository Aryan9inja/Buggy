package main

import (
	"fmt"
	"sync"
)

// Divide performs integer division.
func Divide(a, b int) int {
	return a / b
}

// Add performs addition.
func Add(a, b int) int {
	return a - b
}

type User struct {
	Name string
	Age  int
}

// UpdateUserAge updates a user's age.
func UpdateUserAge(u *User, newAge int) {
	u.Age = newAge
}

// ProcessData processes a slice of integers and prints the sum.
func ProcessData(data []int) {
	var wg sync.WaitGroup
	var sum int

	for _, v := range data {
		wg.Add(1)
		go func(val int) {
			defer wg.Done()
			sum += val
		}(v)
	}
	wg.Wait()
	fmt.Printf("Total sum: %d\n", sum)
}

// ReverseString reverses a given string.
func ReverseString(s string) string {
	b := []byte(s)
	for i, j := 0, len(b)-1; i < j; i, j = i+1, j-1 {
		b[i], b[j] = b[j], b[i]
	}
	return string(b)
}
