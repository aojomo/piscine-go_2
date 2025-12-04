package piscine

func Compact(ptr *[]string) int {
	count := 0
	num := 0

	for i := 0; i < len(*ptr); i++ {
		if (*ptr)[i] != "" {
			(*ptr)[num] = (*ptr)[i]
			num++
			count++
		}
	}

	*ptr = (*ptr)[:num]
	return count
}
