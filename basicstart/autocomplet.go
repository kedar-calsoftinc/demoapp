package main

import "fmt"

// calculateArea returns the area of a rectangle for the given length and width.
func calculateArea(length, width float64) float64 {
	return length * width
}

// main is the entry point of the program. It demonstrates usage of calculateArea
// by computing the area for sample values and printing the result formatted to two decimal places.
func main() {
	// Call calculateArea with length 5.0 and width 3.0
	area := calculateArea(5.0, 3.0)
	// Print the calculated area with two decimal places and unit
	fmt.Printf("Area: %.2f sq units\n", area)
}
