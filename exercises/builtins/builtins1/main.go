// builtins1
// Make me compile!

// I AM NOT DONE
package main

import "fmt"

func main() {
	morning, noon, evening := 14, 21, 17
	fmt.Println("temperatures:", morning, noon, evening)

	// TODO: Give max and min the temperatures to compare. They take two or more values.
	warmest, coldest := max(), min()
	fmt.Println("warmest:", warmest)
	fmt.Println("coldest:", coldest)
	if warmest != 21 || coldest != 14 {
		panic("the warmest is 21 and the coldest is 14")
	}

	// Strings are ordered too: this is the first name in alphabetical order.
	fmt.Println("first:", min("pear", "apple", "fig"))
}
