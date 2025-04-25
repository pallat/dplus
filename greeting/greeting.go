package greeting

import "fmt"

var Greet = greet

func greet(name ...string) string {
	if len(name) == 0 {
		return "Hello, my friend."
	}
	return fmt.Sprintf("Hello, %s.", name[0])
}
