// slices2
// Make me compile!

// I AM NOT DONE
package main

import "fmt"

func main() {
	names := [4]string{"John", "Maria", "Carl", "Peter"}
	// TODO: Slice the array to get its last two names.
	lastTwoNames := names[] // after figuring out the answer, try with other low/high bounds
	fmt.Println(lastTwoNames)
	if len(lastTwoNames) != 2 || lastTwoNames[0] != "Carl" || lastTwoNames[1] != "Peter" {
		panic("lastTwoNames has to be Carl and Peter")
	}
}
