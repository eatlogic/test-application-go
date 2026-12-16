package main

import (
	"bytes"
	"io"
	"os"
	"testing"
)

func TestMain(t *testing.T) {
	// Capture stdout
	old := os.Stdout
	r, w, _ := os.Pipe()
	os.Stdout = w

	// Run main function
	main()

	// Restore stdout
	w.Close()
	os.Stdout = old

	// Read captured output
	var buf bytes.Buffer
	io.Copy(&buf, r)
	output := buf.String()

	// Verify output
	expected := "Hello World\n"
	if output != expected {
		t.Errorf("Expected %q, got %q", expected, output)
	}
}

func TestMainOutput(t *testing.T) {
	// Alternative test using bytes.Buffer directly
	var buf bytes.Buffer
	
	// Redirect stdout to buffer
	old := os.Stdout
	r, w, _ := os.Pipe()
	os.Stdout = w

	// Execute main
	main()

	// Close writer and restore stdout
	w.Close()
	os.Stdout = old

	// Read the output
	io.Copy(&buf, r)
	
	// Check if output contains "Hello World"
	output := buf.String()
	if output != "Hello World\n" {
		t.Fatalf("Expected 'Hello World\\n', got %q", output)
	}
	
	// Also verify it starts with "Hello World"
	if len(output) < 11 {
		t.Fatalf("Output too short: %q", output)
	}
	
	if output[:11] != "Hello World" {
		t.Errorf("Output should start with 'Hello World', got %q", output[:11])
	}
}
