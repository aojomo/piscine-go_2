package piscine

func Rot14(s string) string {
	var result string
	for _, c := range s {

		if c >= 'A' && c <= 'Z' {
			result += string('A' + (c-'A'+14)%26)
		} else if c >= 'a' && c <= 'z' {
			result += string('a' + (c-'a'+14)%26)
		} else {
			result += string(c)
		}
	}
	return result
}
