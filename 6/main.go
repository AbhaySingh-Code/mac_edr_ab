package main

import (
	"bytes"
	"context"
	"fmt"
	"os"
	"os/exec"
	"os/signal"
	"strings"
	"syscall"
	"time"
)

// Process represents parsed system process data
type Process struct {
	PID				string
	PPID 			string
	Command 		string
}

func main(){
	//1. Setup a context that listens
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	//2. Enforce a strict timeout on the command execution
	ctx, cancel := context.WithTimeout(ctx, 100*time.Millisecond)
	defer cancel()

	fmt.Println("Fetching system process.....")

	//3. Define the command (shelling out to 'ps')
	// We avoid passing a raw string to shell provider like /bin/sh -c to mitigate injection risks
	cmd := exec.CommandContext(ctx, "ps", "-eo", "pid,ppid,comm")

	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	//4. Run the command and wait for completion
	if err := cmd.Run(); err != nil {
		if ctx.Err() == context.DeadlineExceeded {
			fmt.Fprintf(os.Stderr, "Error: command timed out\n")
			os.Exit(1)
		}
		fmt.Fprintf(os.Stderr, "Execution failed: %v\nStderr: %s\n", err, stderr.String())
	}

	//5. Parse the output
	processes, err := parsePSOutput(stdout.String())
	if err != nil {
		fmt.Fprintf(os.Stderr, "Parsing err: %v", err)
		os.Exit(1)
	}

	//6. Output the structured data
	fmt.Printf("\n-%8s %-8s %s\n", "PID", "PPID", "COMMAND")
	fmt.Println(strings.Repeat("-", 40))
	//for _, proc := range processes[:min(15, len(processes))] {
	for _, proc := range processes {
		fmt.Printf("%-8s %-8s %s\n", proc.PID, proc.PPID, proc.Command)
	}
}

//parsePSOutput processes the raw tabular data from ps
func parsePSOutput(output string) ([]Process, error){
	lines := strings.Split(strings.TrimSpace(output), "\n")
	if len(lines) <=1 {
		return nil, fmt.Errorf("no process found or empty output")
	}

	var procs []Process

	//skip the header line (PID PPID COMM)
	for _, line := range lines[1:]{
		//Fields splits on arbitary whitespace
		fields := strings.Fields(line)
		if len(fields) < 3 {
			continue // skip malformed lines or processes with empty names
		}

		//If the command name has spaces, fields might be longer than 3.
		//Join remaining fields to capture the full command path/name
		comm := strings.Join(fields[2:], " ")

		procs = append(procs, Process{
			PID: fields[0],
			PPID: fields[1],
			Command: comm,
		})
	}
	return procs, nil
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}