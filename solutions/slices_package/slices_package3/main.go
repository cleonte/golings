// slices_package3
// Make me compile!

package main

import (
	"fmt"
	"slices"
)

func main() {
	guests := []string{"ana", "carl", "maria", "john"}

	invited := slices.Contains(guests, "maria")
	fmt.Println("maria is invited:", invited)
	position := slices.Index(guests, "john")
	fmt.Println("john is at position", position)

	// A function says what a match is: the first name that is longer than four letters.
	fmt.Println("first long name at", slices.IndexFunc(guests, func(name string) bool { return len(name) > 4 }))
	if !invited || position != 3 {
		panic("maria is invited and john is at position 3")
	}
}
