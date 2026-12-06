// slices3
// Make me compile!

// I AM NOT DONE
package main

import "fmt"

func main() {
	names := []string{"John", "Maria", "Carl", "Peter"}
	// TODO: Add one more name to the slice.
	names = append()
	fmt.Println(names)
	if len(names) != 5 {
		panic(fmt.Sprintf("names has %d names, want one more than before", len(names)))
	}
}
