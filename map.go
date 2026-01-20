package piscine

func Map(f func(int) bool, a []int) []bool {
	result := make([]bool, len(a))
	for i, t := range a {
		result[i] = f(t)
	}
	return result
}
