package main

import (
	"os"

	"github.com/01-edu/z01"
)

func main() {
	input := os.Args[1:]

	for _, i := range input {
		for _, r := range i {
			z01.PrintRune(r)
		}
		z01.PrintRune('\n')
	}
}
