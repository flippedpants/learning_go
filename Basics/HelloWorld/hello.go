package main

import "fmt"

func Hello(name string) string {
	return "Hello " + name
}

// How do you test this? It is good to separate your "domain" code from the outside world (side-effects). The fmt.Println is a side effect (printing to stdout), and the string we send in is our domain.

//This is hard to test. fmt.Println writes to the terminal, and a test can't easily check what was printed. It's a side effect: the function does something to the outside world (prints to stdout) and returns nothing you can inspect.

// Domain code (logic, calculations, building strings) should be pure: inputs in, value out, no printing, no file or network access.
// Side effects (printing, DB calls, HTTP, files) should sit in a thin outer layer that's hard to get wrong.

func main() {
	name := "Daksh"
	fmt.Println(Hello(name))
}
