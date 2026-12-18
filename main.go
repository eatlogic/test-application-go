package main

import (
	"fmt"
	"os"
	"sort"
	"time"

	"github.com/shirou/gopsutil/v3/process"
)

// ProcessInfo holds information about a process
type ProcessInfo struct {
	PID     int32
	Name    string
	CPUPerc float64
}

// GetTopProcesses fetches all processes and returns the top N by CPU usage
func GetTopProcesses(topN int) ([]ProcessInfo, error) {
	// Get all process IDs
	pids, err := process.Pids()
	if err != nil {
		return nil, fmt.Errorf("failed to get process IDs: %w", err)
	}

	var processes []ProcessInfo

	// Iterate through all processes
	for _, pid := range pids {
		proc, err := process.NewProcess(pid)
		if err != nil {
			// Process might have terminated, skip it
			continue
		}

		// Get process name
		name, err := proc.Name()
		if err != nil {
			// If we can't get the name, use "unknown"
			name = "unknown"
		}

		// Get CPU percentage (interval of 100ms for more accurate reading)
		cpuPercent, err := proc.CPUPercent()
		if err != nil {
			// If we can't get CPU usage, skip this process
			continue
		}

		processes = append(processes, ProcessInfo{
			PID:     pid,
			Name:    name,
			CPUPerc: cpuPercent,
		})
	}

	// Sort by CPU percentage in descending order
	sort.Slice(processes, func(i, j int) bool {
		return processes[i].CPUPerc > processes[j].CPUPerc
	})

	// Return top N processes
	if len(processes) < topN {
		return processes, nil
	}
	return processes[:topN], nil
}

// PrintTopProcesses prints the top N processes by CPU usage
func PrintTopProcesses(topN int) error {
	// Sleep briefly to allow CPU percentage calculation to be more accurate
	// gopsutil needs at least one measurement interval
	time.Sleep(100 * time.Millisecond)

	processes, err := GetTopProcesses(topN)
	if err != nil {
		return err
	}

	fmt.Printf("Top %d Processes by CPU Usage:\n", topN)
	fmt.Printf("%-8s %-20s %s\n", "PID", "Name", "CPU%")
	for _, p := range processes {
		fmt.Printf("%-8d %-20s %.1f\n", p.PID, p.Name, p.CPUPerc)
	}

	return nil
}

func main() {
	if err := PrintTopProcesses(10); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}
}
