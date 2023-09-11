// Package explicit provides types and methods for explicit quorums.
//
// In explicit quorums, processes which make up a quorum are listed explicitly.
package explicit

import "gitlab.inf.unibe.ch/crypto/2023.asymmetric.consensus/asymmetric-quorums/pkg/process"

// Explicit defines a quorum as an explicit set of processes.
type Explicit struct {
	processes map[uint]process.Process
}

// New creates a new explicit quorum.
func New(processes []process.Process) Explicit {
	lookup := make(map[uint]process.Process)
	for _, proc := range processes {
		lookup[proc.ID()] = proc
	}

	return Explicit{lookup}
}

// IsFulfilled checks whether a quorum is fulfilled by a set of processes.
//
// A set of processes fulfills an explicit quorum if it is a superset of the explicit quorum.
func (quorum *Explicit) IsFulfilled(processes []process.Process) bool {
	// TODO add test that duplicate processes are ignored
	// Alternatively: Assuming processes argument has no duplicates we can get away by simply counting.
	found := make(map[uint]bool)
	for id := range quorum.processes {
		found[id] = false
	}

	for _, proc := range processes {
		if quorum.Contains(proc) {
			found[proc.ID()] = true
		}
	}

	for _, success := range found {
		if !success {
			return false
		}
	}
	return true
}

// Contains checks whether a specific process is contained in the quorum.
func (quorum *Explicit) Contains(process process.Process) bool {
	_, ok := quorum.processes[process.ID()]
	return ok
}

// ContainsAny checks whether any of the listed processes is contained in the quorum.
func (quorum *Explicit) ContainsAny(processes []process.Process) bool {
	for _, proc := range processes {
		if _, ok := quorum.processes[proc.ID()]; ok {
			return ok
		}
	}

	return false
}
