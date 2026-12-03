package main

import (
	"testing"
)

func TestGetMessage(t *testing.T) {
	expected := "Hello, I am goapp!"
	actual := GetMessage()
	
	if actual != expected {
		t.Errorf("GetMessage() = %q, want %q", actual, expected)
	}
}
