// structs1
// Make me compile!

package main

import "fmt"

type Person struct {
	name string
	age  int
}

func main() {
	person := Person{name: "John", age: 32}
	fmt.Printf("Person %s and age %d", person.name, person.age)
	if person.name != "John" || person.age != 32 {
		panic("the person is John, 32 years old")
	}
}
