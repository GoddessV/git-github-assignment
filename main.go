// Simple Go Calculator
// Prompts the user for two integers and displays their sum.
package main

import "fmt"

func main() {
	var num1, num2 int // the two integers entered by the user

	fmt.Println("=== Simple Go Calculator ===")

	// Read the two integers from the user
	fmt.Print("Enter the first integer: ")
	fmt.Scan(&num1)
	fmt.Print("Enter the second integer: ")
	fmt.Scan(&num2)

	// Compute and display the sum
	sum := num1 + num2
	fmt.Printf("Sum: %d + %d = %d\n", num1, num2, sum)
}
