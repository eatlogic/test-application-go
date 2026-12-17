package main

import (
	"fmt"
	"io"
	"os"
)

func main() {
	hello(os.Stdout)
}

// hello writes "Hello World" to the provided writer
func hello(w io.Writer) {
	fmt.Fprintln(w, "Hello World")
}
