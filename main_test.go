package main

import (
	"testing"

	"github.com/shirou/gopsutil/v3/process"
)

func TestGetTopProcesses(t *testing.T) {
	tests := []struct {
		name    string
		topN    int
		wantErr bool
	}{
		{
			name:    "Get top 10 processes",
			topN:    10,
			wantErr: false,
		},
		{
			name:    "Get top 5 processes",
			topN:    5,
			wantErr: false,
		},
		{
			name:    "Get top 1 process",
			topN:    1,
			wantErr: false,
		},
		{
			name:    "Get top 100 processes (more than available)",
			topN:    100,
			wantErr: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			processes, err := GetTopProcesses(tt.topN)
			if (err != nil) != tt.wantErr {
				t.Errorf("GetTopProcesses() error = %v, wantErr %v", err, tt.wantErr)
				return
			}

			if err != nil {
				return
			}

			// Verify we got some processes
			if len(processes) == 0 {
				t.Error("GetTopProcesses() returned no processes")
				return
			}

			// Verify we don't get more than requested
			if len(processes) > tt.topN {
				t.Errorf("GetTopProcesses() returned %d processes, expected at most %d", len(processes), tt.topN)
			}

			// Verify processes are sorted by CPU usage (descending)
			for i := 0; i < len(processes)-1; i++ {
				if processes[i].CPUPerc < processes[i+1].CPUPerc {
					t.Errorf("Processes not sorted correctly: processes[%d].CPUPerc (%.2f) < processes[%d].CPUPerc (%.2f)",
						i, processes[i].CPUPerc, i+1, processes[i+1].CPUPerc)
				}
			}

			// Verify each process has valid data
			for i, p := range processes {
				if p.PID <= 0 {
					t.Errorf("Process %d has invalid PID: %d", i, p.PID)
				}
				if p.Name == "" {
					t.Errorf("Process %d (PID %d) has empty name", i, p.PID)
				}
				if p.CPUPerc < 0 {
					t.Errorf("Process %d (PID %d) has negative CPU percentage: %.2f", i, p.PID, p.CPUPerc)
				}
			}
		})
	}
}

func TestProcessInfo(t *testing.T) {
	// Test that ProcessInfo struct works correctly
	p := ProcessInfo{
		PID:     1234,
		Name:    "test-process",
		CPUPerc: 45.5,
	}

	if p.PID != 1234 {
		t.Errorf("ProcessInfo.PID = %d, want 1234", p.PID)
	}
	if p.Name != "test-process" {
		t.Errorf("ProcessInfo.Name = %s, want test-process", p.Name)
	}
	if p.CPUPerc != 45.5 {
		t.Errorf("ProcessInfo.CPUPerc = %.2f, want 45.5", p.CPUPerc)
	}
}

func TestGetTopProcessesReturnsValidProcesses(t *testing.T) {
	// Get at least one process
	processes, err := GetTopProcesses(1)
	if err != nil {
		t.Fatalf("GetTopProcesses() error = %v", err)
	}

	if len(processes) == 0 {
		t.Fatal("GetTopProcesses() returned no processes")
	}

	// Verify the process actually exists
	p := processes[0]
	proc, err := process.NewProcess(p.PID)
	if err != nil {
		t.Fatalf("Process with PID %d does not exist: %v", p.PID, err)
	}

	// Verify we can get the name
	name, err := proc.Name()
	if err != nil {
		t.Logf("Warning: could not get name for process %d: %v", p.PID, err)
	} else if name == "" {
		t.Errorf("Process %d has empty name", p.PID)
	}
}

func TestPrintTopProcesses(t *testing.T) {
	// This is mainly a smoke test to ensure the function doesn't crash
	tests := []struct {
		name    string
		topN    int
		wantErr bool
	}{
		{
			name:    "Print top 10 processes",
			topN:    10,
			wantErr: false,
		},
		{
			name:    "Print top 1 process",
			topN:    1,
			wantErr: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := PrintTopProcesses(tt.topN)
			if (err != nil) != tt.wantErr {
				t.Errorf("PrintTopProcesses() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func BenchmarkGetTopProcesses(b *testing.B) {
	for i := 0; i < b.N; i++ {
		_, err := GetTopProcesses(10)
		if err != nil {
			b.Fatalf("GetTopProcesses() error = %v", err)
		}
	}
}
