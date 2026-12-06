// maps1
// Make me compile!

package main

import "fmt"

func main() {
	// Map with people names and their ages
	m := make(map[string]int)

	m["John"] = 30
	m["Ana"] = 21

	john, ana := m["John"], m["Ana"]
	fmt.Printf("John is %d and Ana is %d", john, ana)
	if john != 30 || ana != 21 {
		panic("John is 30 and Ana is 21")
	}
}
