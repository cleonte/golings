// slices3
// Make me compile!

package main

import "fmt"

func main() {
	names := []string{"John", "Maria", "Carl", "Peter"}
	names = append(names, "Ana")
	fmt.Println(names)
	if len(names) != 5 {
		panic(fmt.Sprintf("names has %d names, want one more than before", len(names)))
	}
}
