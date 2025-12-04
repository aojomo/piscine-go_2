package piscine

func StringToIntSlice(str string) []int {
	result := make([]int, len(str))

	for i, ch := range str {
		result[i] = int(ch)
	}

	return result
}
