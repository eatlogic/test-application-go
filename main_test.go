package main

import (
	"bytes"
	"io"
	"os"
	"testing"
)

// TestGetMessage tests the getMessage function
func TestGetMessage(t *testing.T) {
	expected := "Hello, I am goapp!"
	got := getMessage()
	
	if got != expected {
		t.Errorf("getMessage() = %q; want %q", got, expected)
	}
}

// TestMain tests the main function output
func TestMain_Output(t *testing.T) {
	// Save original stdout
	oldStdout := os.Stdout
	
	// Create a pipe to capture stdout
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatalf("failed to create pipe: %v", err)
	}
	
	// Redirect stdout to the pipe
	os.Stdout = w
	
	// Run main
	main()
	
	// Close writer and restore stdout
	w.Close()
	os.Stdout = oldStdout
	
	// Read captured output
	var buf bytes.Buffer
	_, err = io.Copy(&buf, r)
	if err != nil {
		t.Fatalf("failed to read from pipe: %v", err)
	}
	
	expected := "Hello, I am goapp!\n"
	got := buf.String()
	
	if got != expected {
		t.Errorf("main() output = %q; want %q", got, expected)
	}
}
