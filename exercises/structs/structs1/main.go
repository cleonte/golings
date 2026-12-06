// structs1
// Make me compile!
//
// I AM NOT DONE
package main

import "fmt"

// TODO: Give Person a name and an age.
type Person struct {

}

func main() {
	// TODO: Create the person this line prints: John, 32 years old.
	fmt.Printf("Person %s and age %d", person.name, person.age)
	if person.name != "John" || person.age != 32 {
		panic("the person is John, 32 years old")
	}
}
