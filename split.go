package piscine

func Split(str, charset string) []string {
	resp := []string{}
	new := ""
	charIndex := 0

	for i := 0; i < len(str); i++ {
		if str[i] == charset[charIndex] {
			if charIndex == len(charset)-1 {
				if new != "" {
					resp = append(resp, new)
					new = ""
				}
				charIndex = 0
			} else {
				charIndex++
			}
		} else {
			if charIndex > 0 {
				new += charset[:charIndex]
				i -= charIndex
				charIndex = 0
			} else {
				new += string(str[i])
			}
		}
	}

	if new != "" {
		resp = append(resp, new)
	}

	return resp
}
