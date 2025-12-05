package piscine

func PodiumPosition(podium [][]string) [][]string {
	// Create a new slice with the same length
	result := make([][]string, len(podium))

	// Reverse the order
	for i := range podium {
		result[i] = podium[len(podium)-1-i]
	}

	return result
}
