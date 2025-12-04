package piscine

import (
	"fmt"

	"github.com/01-edu/z01"
)

func DealAPackOfCards(deck []int) {
	for p := 1; p <= 4; p++ {
		fmt.Printf("Player %d: ", p)

		start := (p - 1) * 3

		for i := 0; i < 3; i++ {
			fmt.Printf("%d", deck[start+i])
			if i < 2 {
				fmt.Printf(", ")
			}
		}

		z01.PrintRune('\n')
	}
}
