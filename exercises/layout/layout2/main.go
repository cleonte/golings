// layout2
// Make me compile!

// I AM NOT DONE
package main

import (
	"fmt"
	"strings"

	"github.com/cleonte/golings/exercises/layout/layout2/lib"
	"github.com/cleonte/golings/exercises/layout/layout2/tools"
)

func main() {
	description := tools.Describe()
	fmt.Println(description)
	if token := lib.Token(); !strings.Contains(description, token) {
		panic(fmt.Sprintf("Describe() = %q: it has to use lib.Token(), which is %q", description, token))
	}
}
