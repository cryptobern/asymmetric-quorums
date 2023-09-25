// Package process provides types and methods for handling processes of a distributed system.
package process

import (
	"fmt"
	"slices"
	"strconv"

	"gitlab.inf.unibe.ch/crypto/2023.asymmetric.consensus/asymmetric-quorums/pkg/set"
)

// ID uniquely identifies a process.
type ID uint

// Process defines the interface which has to be implemented by processes to
// work with objects implementing the Quorum interface.
type Process interface {
	ID() ID
	fmt.Stringer
}

// Set is a set of processes.
type Set = set.Set[Process]

// TestProcess is a minimal implementation of the Process interface. It's used
// within this project for unit tests.
type TestProcess struct {
	ManualID ID
}

// ID returns a unique ID of a process.
func (p *TestProcess) ID() ID {
	return p.ManualID
}

func (p *TestProcess) String() string {
	return fmt.Sprintf("%d", p.ID())
}

// SortedIDs returns a slice containing the process' IDs, in numerically
// ascending order.
func SortedIDs(processes []Process) []ID {
	out := make([]ID, len(processes))

	for idx, proc := range processes {
		out[idx] = proc.ID()
	}

	slices.Sort(out)

	return out
}

// SortedStringIDs returns a slice containing the process' IDs, as strings,
// in numerically ascending order.
func SortedStringIDs(processes []Process) []string {
	out := make([]string, len(processes))

	for idx, id := range SortedIDs(processes) {
		out[idx] = strconv.FormatUint(uint64(id), 10)
	}

	return out
}
