package main

import (
	"fmt"
	"os"
	"strconv"
)

func main() {
	if len(os.Args) != 4 {
		return // Exit if not exactly three arguments
	}
	a, err1 := strconv.Atoi(os.Args[1])
	operator := os.Args[2]
	b, err2 := strconv.Atoi(os.Args[3])
	if err1 != nil || err2 != nil {
		return // Exit if conversion from string to int fails
	}
	switch operator {
	case "+":
		result := a + b
		// If both inputs are positive and the result is negative, or if both are negative and the result is positive, then there's an overflow
		if (a > 0 && b > 0 && result < 0) || (a < 0 && b < 0 && result > 0) {
			return // Do not print anything in case of overflow
		}
		fmt.Println(result)
	case "-":
		result := a - b
		// Similar check for subtraction
		if (a < 0 && b > 0 && result > 0) || (a > 0 && b < 0 && result < 0) {
			return // Do not print anything in case of overflow
		}
		fmt.Println(result)
	case "*":
		result := a * b
		// Multiplication checks are more complex because they depend on the magnitude of a and b
		if a != 0 && b != 0 {
			if a == result/b && b == result/a {
				fmt.Println(result)
			} // if the division does not give the original number, there was an overflow
		} else {
			fmt.Println(result) // if one of the numbers is 0, then there's no risk of overflow
		}
	case "/":
		if b == 0 {
			fmt.Println("No division by 0")
		} else {
			fmt.Println(a / b)
		}
	case "%":
		if b == 0 {
			fmt.Println("No modulo by 0")
		} else {
			fmt.Println(a % b)
		}
	default:
		return // If the operator is not recognized, do nothing.
	}
}
