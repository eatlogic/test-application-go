package main

import "fmt"

// getMessage returns the greeting message
func getMessage() string {
	return "Hello, I am goapp!"
}

func main() {
	fmt.Println(getMessage())
}
