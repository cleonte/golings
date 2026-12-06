// arrays1
// Make me compile!

// I AM NOT DONE
package main

import "fmt"

func main() {
	var colors [3]string

	colors[0] = "red"
	colors[1] = "green"
	colors[2] = "blue"

	// TODO: Print the first and the last color: pick them from the array by index.
	first, last := colors[], colors[]
	fmt.Printf("First color is %s\n", first)
	fmt.Printf("Last color is %s\n", last)
	if first != "red" || last != "blue" {
		panic("the first color is red and the last one is blue")
	}
}
