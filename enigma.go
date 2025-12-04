package piscine

func Enigma(a ***int, b *int, c *******int, d ****int) {
	// Extract all values
	valA := ***a
	valB := *b
	valC := *******c
	valD := ****d

	// Perform the rotation:
	// a → c → d → b → a
	*******c = valA
	****d = valC
	*b = valD
	***a = valB
}
