package main

import (
	"os"

	"github.com/01-edu/z01"
)

func main() {
	input := os.Args[1:]

	for i := len(input) - 1; i >= 0; i-- {

		for _, r := range input[i] {
			z01.PrintRune(r)
		}
		z01.PrintRune('\n')
	}
}
