// methods5
// Make me compile!

package main

import "fmt"

type Counter struct {
	count int
}

func (c *Counter) Increment() {
	c.count++
}

// Incrementer is any type that has an Increment method. A variable of this
// type can hold any value that has the method in its method set.
type Incrementer interface {
	Increment()
}

func main() {
	c := Counter{}

	var i Incrementer = &c
	i.Increment()

	fmt.Println("count:", c.count)
	if c.count != 1 {
		panic(fmt.Sprintf("count is %d, want 1: Increment has to change c itself", c.count))
	}
}
