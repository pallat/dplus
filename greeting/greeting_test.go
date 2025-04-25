package greeting

import "testing"

func TestGreetAName(t *testing.T) {
	given := "Bob"
	expect := "Hello, Bob."

	actual := greet(given)

	if actual != expect {
		t.Errorf("given a name %s, expect %q but actual %q", given, expect, actual)
	}
}
func TestGreetJames(t *testing.T) {
	given := "James"
	expect := "Hello, James."

	actual := greet(given)

	if actual != expect {
		t.Errorf("given a name %s, expect %q but actual %q", given, expect, actual)
	}
}

func TestGreetEmpty(t *testing.T) {
	expect := "Hello, my friend."

	actual := greet()

	if actual != expect {
		t.Errorf("given a name %s, expect %q but actual %q", "empty name", expect, actual)
	}
}
