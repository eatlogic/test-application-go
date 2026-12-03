package main

import "fmt"

func main() {
	message := GetMessage()
	fmt.Println(message)
}

// GetMessage returns the greeting message
func GetMessage() string {
	return "Hello, I am goapp!"
}
