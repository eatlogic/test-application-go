package main

import (
	"bytes"
	"io"
	"os"
	"testing"
)

func TestMain_Output(t *testing.T) {
	// Save the original stdout
	oldStdout := os.Stdout
	defer func() { os.Stdout = oldStdout }()

	// Create a pipe to capture stdout
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatalf("Failed to create pipe: %v", err)
	}

	// Replace stdout with our pipe writer
	os.Stdout = w

	// Channel to capture the output
	outputChan := make(chan string)
	go func() {
		var buf bytes.Buffer
		io.Copy(&buf, r)
		outputChan <- buf.String()
	}()

	// Call main function
	main()

	// Close the writer and restore stdout
	w.Close()
	os.Stdout = oldStdout

	// Get the output
	output := <-outputChan

	// Verify the output
	expected := "Hello World\n"
	if output != expected {
		t.Errorf("Expected output %q, but got %q", expected, output)
	}
}

func TestMain_OutputContent(t *testing.T) {
	// Save the original stdout
	oldStdout := os.Stdout
	defer func() { os.Stdout = oldStdout }()

	// Create a pipe to capture stdout
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatalf("Failed to create pipe: %v", err)
	}

	// Replace stdout with our pipe writer
	os.Stdout = w

	// Channel to capture the output
	outputChan := make(chan string)
	go func() {
		var buf bytes.Buffer
		io.Copy(&buf, r)
		outputChan <- buf.String()
	}()

	// Call main function
	main()

	// Close the writer and restore stdout
	w.Close()
	os.Stdout = oldStdout

	// Get the output
	output := <-outputChan

	// Verify the output contains "Hello World"
	if output == "" {
		t.Error("Expected non-empty output, but got empty string")
	}

	// Check if it contains the expected text (case-sensitive)
	expectedSubstring := "Hello World"
	if !contains(output, expectedSubstring) {
		t.Errorf("Expected output to contain %q, but got %q", expectedSubstring, output)
	}
}

// Helper function to check if a string contains a substring
func contains(s, substr string) bool {
	return len(s) >= len(substr) && (s == substr || len(s) > len(substr) && findSubstring(s, substr))
}

func findSubstring(s, substr string) bool {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}
