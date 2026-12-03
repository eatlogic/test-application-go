package main

import (
	"bytes"
	"os"
	"testing"
)

// TestGetMessage tests the getMessage function
func TestGetMessage(t *testing.T) {
	expected := "Hello, I am goapp!"
	actual := getMessage()
	
	if actual != expected {
		t.Errorf("getMessage() = %q, want %q", actual, expected)
	}
}

// TestMain tests the main function output
func TestMain_Output(t *testing.T) {
	// Save original stdout
	oldStdout := os.Stdout
	
	// Create a pipe to capture stdout
	r, w, _ := os.Pipe()
	os.Stdout = w
	
	// Run main function
	main()
	
	// Close writer and restore stdout
	w.Close()
	os.Stdout = oldStdout
	
	// Read captured output
	var buf bytes.Buffer
	buf.ReadFrom(r)
	output := buf.String()
	
	expected := "Hello, I am goapp!\n"
	if output != expected {
		t.Errorf("main() output = %q, want %q", output, expected)
	}
}
