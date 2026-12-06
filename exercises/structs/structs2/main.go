// structs2
// Make me compile!
//
// I AM NOT DONE
package main

import "fmt"

type Person struct {
	// TODO: Don't just create the phone field here: embed a new struct, ContactDetails.
	name string
	age int
}

func main() {
	// TODO: the person's phone is "+01 101 102". Set it when you create the person.
	person := Person{name: "John", age: 32}
	// The phone is reached both ways because the struct is embedded.
	fmt.Printf("%s is %d years old and his phone is %s\n", person.name, person.age, person.phone)
	fmt.Println(person.ContactDetails.phone)
}
