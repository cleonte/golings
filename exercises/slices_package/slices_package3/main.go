// slices_package3
// Make me compile!

// I AM NOT DONE
package main

import (
	"fmt"
	"slices"
)

func main() {
	guests := []string{"ana", "carl", "maria", "john"}

	// TODO: Ask slices.Contains whether "maria" is a guest. It needs the slice and the value.
	invited := slices.Contains(guests)
	fmt.Println("maria is invited:", invited)

	// TODO: Ask slices.Index for the position of "john". It needs the slice and the value.
	position := slices.Index(guests)
	fmt.Println("john is at position", position)

	// A function says what a match is: the first name that is longer than four letters.
	fmt.Println("first long name at", slices.IndexFunc(guests, func(name string) bool { return len(name) > 4 }))
	if !invited || position != 3 {
		panic("maria is invited and john is at position 3")
	}
}
