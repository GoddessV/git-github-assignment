// Simple Go Calculator
// Prompts the user for two integers and displays the results
// of addition, subtraction, multiplication, and division.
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

	// Compute and display the results
	fmt.Printf("Sum: %d + %d = %d\n", num1, num2, num1+num2)
	fmt.Printf("Difference: %d - %d = %d\n", num1, num2, num1-num2)
	fmt.Printf("Product: %d * %d = %d\n", num1, num2, num1*num2)

	// New feature: division, with a check so we never divide by zero
	if num2 != 0 {
		fmt.Printf("Quotient: %d / %d = %.2f\n", num1, num2, float64(num1)/float64(num2))
	} else {
		fmt.Println("Quotient: cannot divide by zero")
	}
}
