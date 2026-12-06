// types5
// Make me compile!

package main

import (
	"fmt"
)

type Meters float64
type Feet float64

func main() {
	height := Meters(2)
	extra := Feet(3)

	total := height + Meters(extra*0.3048)

	fmt.Printf("total: %.2f m\n", total)
	if total < 2.91 || total > 2.92 {
		panic(fmt.Sprintf("total is %.4f m, want about 2.9144", total))
	}
}
