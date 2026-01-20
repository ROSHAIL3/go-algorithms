package piscine

func ConvertBase(nbr, baseFrom, baseTo string) string {
	n := aiBase(nbr, baseFrom)
	return pnBase(n, baseTo)
}

func aiBase(s string, base string) int {
	len_s := len(s)
	len_base := len(base)

	if len_base < 2 {
		return 0
	}

	for i := 0; i < len_base-1; i++ {
		for j := i + 1; j < len_base; j++ {
			if base[i] == base[j] {
				return 0
			}
		}
	}

	var nums [40]int
	count := 0
	for _, char := range s {
		for j, b := range base {
			if char == b {
				nums[count] = j
				count++
			}
		}
	}

	res := 0
	for i := 0; i < len_s; i++ {
		res += nums[i] * pow(len_base, len_s-1-i)
	}
	return res
}

func pow(a int, b int) int {
	if b < 0 {
		return 0
	}
	ans := 1
	for b != 0 {
		ans *= a
		b--
	}
	return ans
}

func pnBase(nbr int, base string) string {
	length := len(base)

	if length < 2 {
		return ""
	}

	for i := 0; i < length-1; i++ {
		for j := i + 1; j < length; j++ {
			if base[i] == base[j] {
				return ""
			}
		}
	}

	var runes [70]rune
	count := 0
	lengthNum := 0
	temp := nbr
	for temp != 0 {
		lengthNum++
		temp = temp / length
	}

	for nbr != 0 {
		rem := nbr % length
		runes[lengthNum-1-count] = rune(base[rem])
		count++
		nbr = nbr / length
	}

	return string(runes[:lengthNum])
}
