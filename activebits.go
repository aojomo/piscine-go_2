package piscine

func ActiveBits(n int) int {
	count := 0
	for n > 0 {
		// n & 1 checks the last bit
		if n&1 == 1 {
			count++
		}
		n = n >> 1 // shift right to check next bit
	}
	return count
}
