package main

import (
	"fmt"
	"os"
	"sort"
	"time"

	"github.com/shirou/gopsutil/v3/process"
)

// ProcessInfo holds process information including CPU usage
type ProcessInfo struct {
	PID     int32
	Name    string
	CPUPerc float64
}

// ProcessGetter is an interface for getting process information
// This allows us to mock process data in tests
type ProcessGetter interface {
	GetProcesses() ([]ProcessInfo, error)
}

// SystemProcessGetter implements ProcessGetter for real system processes
type SystemProcessGetter struct{}

// GetProcesses retrieves all running processes with their CPU usage
func (s *SystemProcessGetter) GetProcesses() ([]ProcessInfo, error) {
	pids, err := process.Pids()
	if err != nil {
		return nil, fmt.Errorf("failed to get process IDs: %w", err)
	}

	var processes []ProcessInfo

	for _, pid := range pids {
		proc, err := process.NewProcess(pid)
		if err != nil {
			// Process may have terminated, skip it
			continue
		}

		name, err := proc.Name()
		if err != nil {
			// Unable to get process name, skip it
			continue
		}

		// Get CPU percentage - we need to call this twice with a small interval
		// to get accurate CPU usage
		cpuPercent, err := proc.CPUPercent()
		if err != nil {
			// Unable to get CPU usage, skip it
			continue
		}

		processes = append(processes, ProcessInfo{
			PID:     pid,
			Name:    name,
			CPUPerc: cpuPercent,
		})
	}

	// Wait a short time and recalculate CPU percentages for more accuracy
	time.Sleep(100 * time.Millisecond)

	for i := range processes {
		proc, err := process.NewProcess(processes[i].PID)
		if err != nil {
			continue
		}

		cpuPercent, err := proc.CPUPercent()
		if err == nil {
			processes[i].CPUPerc = cpuPercent
		}
	}

	return processes, nil
}

// GetTop10ProcessesByCPU returns the top 10 processes by CPU usage
func GetTop10ProcessesByCPU(getter ProcessGetter) ([]ProcessInfo, error) {
	processes, err := getter.GetProcesses()
	if err != nil {
		return nil, err
	}

	// Sort by CPU usage in descending order
	sort.Slice(processes, func(i, j int) bool {
		return processes[i].CPUPerc > processes[j].CPUPerc
	})

	// Return top 10 (or fewer if there are less than 10 processes)
	if len(processes) > 10 {
		return processes[:10], nil
	}

	return processes, nil
}

// DisplayTop10Processes retrieves and displays the top 10 processes by CPU usage
func DisplayTop10Processes(getter ProcessGetter) error {
	topProcesses, err := GetTop10ProcessesByCPU(getter)
	if err != nil {
		return fmt.Errorf("failed to get top processes: %w", err)
	}

	fmt.Println("Top 10 Processes by CPU Usage")
	fmt.Println("================================")
	fmt.Printf("%-10s %-30s %s\n", "PID", "NAME", "CPU %")
	fmt.Println("--------------------------------")

	for _, proc := range topProcesses {
		fmt.Printf("%-10d %-30s %.2f%%\n", proc.PID, proc.Name, proc.CPUPerc)
	}

	return nil
}

func main() {
	getter := &SystemProcessGetter{}

	if err := DisplayTop10Processes(getter); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}
}
