package main

import (
	"os"

	"github.com/01-edu/z01"
)

func main() {
	Args := os.Args
	b := []rune(Args[0])
	for i, t := range b {
		if i > 1 {
			z01.PrintRune(t)
		}
	}
	z01.PrintRune('\n')
}
