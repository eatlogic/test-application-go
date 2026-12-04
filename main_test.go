package main

import (
	"bytes"
	"os"
	"os/exec"
	"strings"
	"testing"
)

func TestGetMessage(t *testing.T) {
	expected := "Hello, I am goapp!"
	result := getMessage()
	
	if result != expected {
		t.Errorf("getMessage() = %q, want %q", result, expected)
	}
}

func TestGetMessageNotEmpty(t *testing.T) {
	result := getMessage()
	
	if result == "" {
		t.Error("getMessage() should not return an empty string")
	}
}

func TestGetMessageContainsGoapp(t *testing.T) {
	result := getMessage()
	
	if !strings.Contains(result, "goapp") {
		t.Errorf("getMessage() = %q, should contain 'goapp'", result)
	}
}

func TestMainOutput(t *testing.T) {
	// Build the program
	cmd := exec.Command("go", "build", "-o", "goapp-test")
	err := cmd.Run()
	if err != nil {
		t.Fatalf("Failed to build program: %v", err)
	}
	defer os.Remove("goapp-test")
	
	// Run the program and capture output
	cmd = exec.Command("./goapp-test")
	var out bytes.Buffer
	cmd.Stdout = &out
	
	err = cmd.Run()
	if err != nil {
		t.Fatalf("Failed to run program: %v", err)
	}
	
	expected := "Hello, I am goapp!\n"
	if out.String() != expected {
		t.Errorf("Program output = %q, want %q", out.String(), expected)
	}
}
