package main

import (
	"bytes"
	"io"
	"os"
	"strings"
	"testing"
)

// TestMainOutput captures stdout and verifies the main function prints "Hello World"
func TestMainOutput(t *testing.T) {
	// Save original stdout
	oldStdout := os.Stdout

	// Create a pipe to capture stdout
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatalf("Failed to create pipe: %v", err)
	}

	// Redirect stdout to the pipe
	os.Stdout = w

	// Channel to capture the output
	outputChan := make(chan string)

	// Start a goroutine to read from the pipe
	go func() {
		var buf bytes.Buffer
		io.Copy(&buf, r)
		outputChan <- buf.String()
	}()

	// Execute main function
	main()

	// Close the write end of the pipe
	w.Close()

	// Restore original stdout
	os.Stdout = oldStdout

	// Get the captured output
	output := <-outputChan

	// Verify the output
	expected := "Hello World\n"
	if output != expected {
		t.Errorf("Expected output %q, but got %q", expected, output)
	}
}

// TestMainOutputContainsHelloWorld verifies that the output contains "Hello World"
func TestMainOutputContainsHelloWorld(t *testing.T) {
	// Save original stdout
	oldStdout := os.Stdout

	// Create a pipe to capture stdout
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatalf("Failed to create pipe: %v", err)
	}

	// Redirect stdout to the pipe
	os.Stdout = w

	// Channel to capture the output
	outputChan := make(chan string)

	// Start a goroutine to read from the pipe
	go func() {
		var buf bytes.Buffer
		io.Copy(&buf, r)
		outputChan <- buf.String()
	}()

	// Execute main function
	main()

	// Close the write end of the pipe
	w.Close()

	// Restore original stdout
	os.Stdout = oldStdout

	// Get the captured output
	output := <-outputChan

	// Verify the output contains "Hello World"
	if !strings.Contains(output, "Hello World") {
		t.Errorf("Expected output to contain %q, but got %q", "Hello World", output)
	}
}

// TestMainOutputTrimmed verifies the trimmed output equals "Hello World"
func TestMainOutputTrimmed(t *testing.T) {
	// Save original stdout
	oldStdout := os.Stdout

	// Create a pipe to capture stdout
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatalf("Failed to create pipe: %v", err)
	}

	// Redirect stdout to the pipe
	os.Stdout = w

	// Channel to capture the output
	outputChan := make(chan string)

	// Start a goroutine to read from the pipe
	go func() {
		var buf bytes.Buffer
		io.Copy(&buf, r)
		outputChan <- buf.String()
	}()

	// Execute main function
	main()

	// Close the write end of the pipe
	w.Close()

	// Restore original stdout
	os.Stdout = oldStdout

	// Get the captured output
	output := <-outputChan

	// Verify the trimmed output
	trimmedOutput := strings.TrimSpace(output)
	expected := "Hello World"
	if trimmedOutput != expected {
		t.Errorf("Expected trimmed output %q, but got %q", expected, trimmedOutput)
	}
}
