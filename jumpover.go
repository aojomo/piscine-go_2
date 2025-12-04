package piscine

func JumpOver(str string) string {
	// If string is empty or has no third character, return "\n"
	if len(str) < 3 {
		return "\n"
	}

	result := ""
	for i := 2; i < len(str); i += 3 {
		result += string(str[i])
	}

	return result + "\n"
}
