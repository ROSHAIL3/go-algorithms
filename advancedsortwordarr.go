package piscine

// AdvancedSortWordArr sorts a slice of strings 'array' based on the comparison function 'f'.
func AdvancedSortWordArr(array []string, f func(a, b string) int) {
	// Declare a variable 'temp' for temporary storage during swapping.
	temp := ""
	// Initialize a variable 'count' to store the length of the 'array' slice.
	count := 0
	// Count the number of elements in the 'array' slice.
	for c := range array {
		count = c + 1
	}
	// Iterate over indices of the 'array' slice to control sorting.
	for i := 0; i < count-1; i++ {
		// Nested loop to compare elements starting from the i-th index.
		for j := i + 1; j < count; j++ {
			// Compare elements at indices i and j using the comparison function 'f'.
			if f(array[i], array[j]) > 0 {
				// If comparison function returns positive value, swap the elements.
				temp = array[i]
				array[i] = array[j]
				array[j] = temp
			}
		}
	}
}
