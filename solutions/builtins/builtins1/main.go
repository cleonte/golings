// builtins1
// Make me compile!

package main

import "fmt"

func main() {
	morning, noon, evening := 14, 21, 17
	fmt.Println("temperatures:", morning, noon, evening)

	warmest, coldest := max(morning, noon, evening), min(morning, noon, evening)
	fmt.Println("warmest:", warmest)
	fmt.Println("coldest:", coldest)
	if warmest != 21 || coldest != 14 {
		panic("the warmest is 21 and the coldest is 14")
	}

	// Strings are ordered too: this is the first name in alphabetical order.
	fmt.Println("first:", min("pear", "apple", "fig"))
}
