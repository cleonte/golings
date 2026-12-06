// structs3
// Make me compile!
//
// I AM NOT DONE
package main

import (
	"fmt"
	"os"
)

type Person struct {
	firstName string
	lastName  string
}

func main() {
	person := Person{firstName: "Maurício", lastName: "Antunes"}
	// TODO: Give Person a FullName method that returns the first and the last name.
	fullName := person.FullName()
	fmt.Printf("Person full name is: %s\n", fullName) // here it must output Person full name is: Maurício Antunes
	if want := "Maurício Antunes"; fullName != want {
		fmt.Printf("FullName() returned %q, want %q\n", fullName, want)
		os.Exit(1)
	}
}
