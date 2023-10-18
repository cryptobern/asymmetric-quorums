// Package process provides types and methods for handling processes of a distributed system.
package process

import (
	"cmp"
	"encoding/binary"
	"fmt"
	"hash"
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
type Set = set.Generic[Process]

// NewSet initializes a new `Set`.
func NewSet(processes ...Process) *Set {
	return set.NewGeneric(Hasher, processes...)
}

// NewSetWithCapacity intializes a new `Set` with a capacity hint.
func NewSetWithCapacity(capacity int, processes ...Process) *Set {
	return set.NewGenericWithCapacity(Hasher, capacity, processes...)
}

// Hasher hashes processes.
func Hasher(item Process, hashFn hash.Hash64) uint64 {
	buf := make([]byte, 9)
	buf[0] = set.ProcessDomainSeparation

	binary.LittleEndian.PutUint64(buf[1:9], uint64(item.ID()))

	hashFn.Write(buf)

	return hashFn.Sum64()
}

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

// Sorted returns a slice containing processes sorted in ascending order of their IDs.
func Sorted(processes []Process) []Process {
	out := make([]Process, len(processes))
	copy(out, processes)

	slices.SortFunc(out, func(a, b Process) int {
		return cmp.Compare(a.ID(), b.ID())
	})

	return out
}

// SortedIDs returns a slice containing the process' IDs, in numerically
// ascending order.
func SortedIDs(processes []Process) []ID {
	out := make([]ID, len(processes))

	for idx, proc := range Sorted(processes) {
		out[idx] = proc.ID()
	}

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
