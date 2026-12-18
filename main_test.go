package main

import (
	"bytes"
	"io"
	"os"
	"testing"
)

func TestPrintMessage(t *testing.T) {
	// Capture stdout
	old := os.Stdout
	r, w, _ := os.Pipe()
	os.Stdout = w

	// Execute the function
	printMessage()

	// Restore stdout
	w.Close()
	os.Stdout = old

	// Read captured output
	var buf bytes.Buffer
	io.Copy(&buf, r)
	output := buf.String()

	// Verify the output
	expected := "Hello eatlogic\n"
	if output != expected {
		t.Errorf("Expected %q, got %q", expected, output)
	}
}

func TestMain(t *testing.T) {
	// Capture stdout
	old := os.Stdout
	r, w, _ := os.Pipe()
	os.Stdout = w

	// Execute main function
	main()

	// Restore stdout
	w.Close()
	os.Stdout = old

	// Read captured output
	var buf bytes.Buffer
	io.Copy(&buf, r)
	output := buf.String()

	// Verify the output
	expected := "Hello eatlogic\n"
	if output != expected {
		t.Errorf("Expected %q, got %q", expected, output)
	}
}
