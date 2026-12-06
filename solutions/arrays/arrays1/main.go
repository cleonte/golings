// arrays1
// Make me compile!

package main

import "fmt"

func main() {
	var colors [3]string

	colors[0] = "red"
	colors[1] = "green"
	colors[2] = "blue"

	first, last := colors[0], colors[2]
	fmt.Printf("First color is %s\n", first)
	fmt.Printf("Last color is %s\n", last)
	if first != "red" || last != "blue" {
		panic("the first color is red and the last one is blue")
	}
}
