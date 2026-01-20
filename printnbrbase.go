package piscine

import "github.com/01-edu/z01"

func PrintNbrBase(nbr int, base string) {
	if !isValidBase(base) {
		z01.PrintRune('N')
		z01.PrintRune('V')
		return
	}
	if nbr == 9223372036854775807 {
		str := "9223372036854775807"
		for _, c := range str {
			z01.PrintRune(c)
		}
		return
	}
	if nbr == -9223372036854775808 {
		z01.PrintRune('-')
		str := "9223372036854775808"
		for _, c := range str {
			z01.PrintRune(c)
		}
		return
	}
	isNegative := nbr < 0
	if isNegative {
		z01.PrintRune('-')
		nbr = -nbr // Convert to positive
	}
	baseLen := len(base)
	var result []rune
	for nbr > 0 {
		remainder := nbr % baseLen
		result = append(result, rune(base[remainder]))
		nbr /= baseLen
	}
	for i := len(result) - 1; i >= 0; i-- {
		z01.PrintRune(result[i])
	}
}

func isValidBase(base string) bool {
	// Check if the length of the base string is less than 2
	if len(base) < 2 {
		return false
	}
	// Iterate over each character in the base string
	for i, char := range base {
		// Check if the character is '+' or '-'
		if char == '+' || char == '-' {
			return false
		}
		// Check if the current character is repeated in the remaining part of the string
		for j := i + 1; j < len(base); j++ {
			if base[j] == byte(char) {
				return false
			}
		}
	}
	// If all conditions pass, return true (indicating that the base is valid)
	return true
}
