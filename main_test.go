package main

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"
	"testing"
)

// MockProcessGetter implements ProcessGetter for testing
type MockProcessGetter struct {
	processes []ProcessInfo
	err       error
}

func (m *MockProcessGetter) GetProcesses() ([]ProcessInfo, error) {
	if m.err != nil {
		return nil, m.err
	}
	return m.processes, nil
}

func TestGetTop10ProcessesByCPU(t *testing.T) {
	tests := []struct {
		name          string
		processes     []ProcessInfo
		expectedLen   int
		expectedFirst string
		expectedError bool
		mockError     error
	}{
		{
			name: "returns top 10 processes sorted by CPU",
			processes: []ProcessInfo{
				{PID: 1, Name: "process1", CPUPerc: 5.5},
				{PID: 2, Name: "process2", CPUPerc: 15.2},
				{PID: 3, Name: "process3", CPUPerc: 2.1},
				{PID: 4, Name: "process4", CPUPerc: 25.8},
				{PID: 5, Name: "process5", CPUPerc: 10.0},
				{PID: 6, Name: "process6", CPUPerc: 8.3},
				{PID: 7, Name: "process7", CPUPerc: 12.5},
				{PID: 8, Name: "process8", CPUPerc: 30.1},
				{PID: 9, Name: "process9", CPUPerc: 7.9},
				{PID: 10, Name: "process10", CPUPerc: 20.0},
				{PID: 11, Name: "process11", CPUPerc: 18.5},
				{PID: 12, Name: "process12", CPUPerc: 3.2},
			},
			expectedLen:   10,
			expectedFirst: "process8",
			expectedError: false,
		},
		{
			name: "returns all processes when less than 10",
			processes: []ProcessInfo{
				{PID: 1, Name: "process1", CPUPerc: 5.5},
				{PID: 2, Name: "process2", CPUPerc: 15.2},
				{PID: 3, Name: "process3", CPUPerc: 2.1},
			},
			expectedLen:   3,
			expectedFirst: "process2",
			expectedError: false,
		},
		{
			name:          "handles empty process list",
			processes:     []ProcessInfo{},
			expectedLen:   0,
			expectedError: false,
		},
		{
			name:          "handles error from ProcessGetter",
			processes:     nil,
			mockError:     errors.New("failed to get processes"),
			expectedLen:   0,
			expectedError: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mock := &MockProcessGetter{
				processes: tt.processes,
				err:       tt.mockError,
			}

			result, err := GetTop10ProcessesByCPU(mock)

			if tt.expectedError {
				if err == nil {
					t.Errorf("expected error but got none")
				}
				return
			}

			if err != nil {
				t.Errorf("unexpected error: %v", err)
				return
			}

			if len(result) != tt.expectedLen {
				t.Errorf("expected %d processes, got %d", tt.expectedLen, len(result))
			}

			if tt.expectedLen > 0 && result[0].Name != tt.expectedFirst {
				t.Errorf("expected first process to be %s, got %s", tt.expectedFirst, result[0].Name)
			}

			// Verify results are sorted in descending order
			for i := 0; i < len(result)-1; i++ {
				if result[i].CPUPerc < result[i+1].CPUPerc {
					t.Errorf("results not sorted correctly: process %d has CPU %.2f%%, process %d has CPU %.2f%%",
						i, result[i].CPUPerc, i+1, result[i+1].CPUPerc)
				}
			}
		})
	}
}

func TestDisplayTop10Processes(t *testing.T) {
	tests := []struct {
		name           string
		processes      []ProcessInfo
		mockError      error
		expectedError  bool
		expectedOutput []string
	}{
		{
			name: "displays processes correctly",
			processes: []ProcessInfo{
				{PID: 100, Name: "chrome", CPUPerc: 25.5},
				{PID: 200, Name: "firefox", CPUPerc: 15.2},
				{PID: 300, Name: "code", CPUPerc: 10.8},
			},
			expectedError: false,
			expectedOutput: []string{
				"Top 10 Processes by CPU Usage",
				"PID",
				"NAME",
				"CPU %",
				"100",
				"chrome",
				"25.50%",
				"200",
				"firefox",
				"15.20%",
				"300",
				"code",
				"10.80%",
			},
		},
		{
			name:          "handles error from getter",
			mockError:     errors.New("process error"),
			expectedError: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mock := &MockProcessGetter{
				processes: tt.processes,
				err:       tt.mockError,
			}

			// Capture stdout
			old := os.Stdout
			r, w, _ := os.Pipe()
			os.Stdout = w

			err := DisplayTop10Processes(mock)

			w.Close()
			os.Stdout = old

			var buf bytes.Buffer
			io.Copy(&buf, r)
			output := buf.String()

			if tt.expectedError {
				if err == nil {
					t.Errorf("expected error but got none")
				}
				return
			}

			if err != nil {
				t.Errorf("unexpected error: %v", err)
				return
			}

			for _, expected := range tt.expectedOutput {
				if !strings.Contains(output, expected) {
					t.Errorf("expected output to contain '%s', got:\n%s", expected, output)
				}
			}
		})
	}
}

func TestProcessInfoSorting(t *testing.T) {
	processes := []ProcessInfo{
		{PID: 1, Name: "low", CPUPerc: 1.0},
		{PID: 2, Name: "high", CPUPerc: 50.0},
		{PID: 3, Name: "medium", CPUPerc: 25.0},
	}

	mock := &MockProcessGetter{processes: processes}
	result, err := GetTop10ProcessesByCPU(mock)

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	expected := []string{"high", "medium", "low"}
	for i, proc := range result {
		if proc.Name != expected[i] {
			t.Errorf("at position %d, expected %s, got %s", i, expected[i], proc.Name)
		}
	}
}

func TestSystemProcessGetter(t *testing.T) {
	// This test verifies that SystemProcessGetter can retrieve real processes
	// We just check that it doesn't error and returns some processes
	getter := &SystemProcessGetter{}
	processes, err := getter.GetProcesses()

	if err != nil {
		t.Fatalf("failed to get system processes: %v", err)
	}

	// In any running system, there should be at least some processes
	if len(processes) == 0 {
		t.Error("expected at least some processes, got 0")
	}

	// Verify that processes have valid fields
	for _, proc := range processes {
		if proc.PID <= 0 {
			t.Errorf("invalid PID: %d", proc.PID)
		}
		if proc.Name == "" {
			t.Errorf("process %d has empty name", proc.PID)
		}
		if proc.CPUPerc < 0 {
			t.Errorf("process %d has negative CPU usage: %.2f", proc.PID, proc.CPUPerc)
		}
	}
}

func ExampleDisplayTop10Processes() {
	// Create mock data for example
	mock := &MockProcessGetter{
		processes: []ProcessInfo{
			{PID: 1234, Name: "example-process", CPUPerc: 45.5},
			{PID: 5678, Name: "another-process", CPUPerc: 25.3},
		},
	}

	DisplayTop10Processes(mock)
	// Output will vary based on actual system processes
}

func BenchmarkGetTop10ProcessesByCPU(b *testing.B) {
	// Create a large mock process list
	processes := make([]ProcessInfo, 1000)
	for i := 0; i < 1000; i++ {
		processes[i] = ProcessInfo{
			PID:     int32(i),
			Name:    fmt.Sprintf("process%d", i),
			CPUPerc: float64(i % 100),
		}
	}

	mock := &MockProcessGetter{processes: processes}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		GetTop10ProcessesByCPU(mock)
	}
}
