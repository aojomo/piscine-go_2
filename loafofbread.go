package piscine

func LoafOfBread(str string) string {

	result := ""
	word := ""
	count := 0

	nonSpace := 0
	for _, r := range str {
		if r != ' ' {
			nonSpace++
		}
	}
	if nonSpace < 5 {
		return "Invalid Output\n"
	}

	for _, r := range str {
		if r == ' ' {
			continue
		}

		word += string(r)
		count++

		if count == 5 {
			result += word + " "
			word = ""
			count = 0

			skip := true
			continue
		}

	}

	if len(result) > 0 && result[len(result)-1] == ' ' {
		result = result[:len(result)-1]
	}

	return result + "\n"
}
