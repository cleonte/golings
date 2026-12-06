// slices2
// Make me compile!

package main

import "fmt"

func main() {
	names := [4]string{"John", "Maria", "Carl", "Peter"}
	lastTwoNames := names[2:] // after figuring out the answer, try with other low/high bounds
	fmt.Println(lastTwoNames)
	if len(lastTwoNames) != 2 || lastTwoNames[0] != "Carl" || lastTwoNames[1] != "Peter" {
		panic("lastTwoNames has to be Carl and Peter")
	}
}
