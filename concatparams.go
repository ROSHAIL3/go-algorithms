package piscine

func ConcatParams(args []string) string {
	res := ""
	for i, arg := range args {
		if i > 0 {
			res += "\n"
		}
		res += arg
	}
	return res
}
