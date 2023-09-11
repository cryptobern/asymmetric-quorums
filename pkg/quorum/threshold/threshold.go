// Package threshold provides types and methods for threshold quorums.
//
// In threshold quorums, processes which make up a quorum are defined as any subset of at least `anyOf` processes out of the set of total processes.
package threshold

import (
	"gitlab.inf.unibe.ch/crypto/2023.asymmetric.consensus/asymmetric-quorums/pkg/process"
	"gitlab.inf.unibe.ch/crypto/2023.asymmetric.consensus/asymmetric-quorums/pkg/quorum/explicit"
)

// Threshold defines a k-out-of quorum, which is fulfilled by any k out of the
// given set of processes.
type Threshold struct {
	quorum explicit.Explicit
	anyOf  uint
}

// New creates a new threshold quorum.
func New(processes []process.Process, anyOf uint) Threshold {
	quorum := explicit.New(processes)

	return Threshold{quorum, anyOf}
}

// IsFulfilled checks whether an quorum is fulfilled by a set of processes.
//
// A set of processes fulfills a threshold quorum if at least `anyOf` of those processes are contained in the quorum's set of processes.
func (quorum *Threshold) IsFulfilled(processes []process.Process) bool {
	count := uint(0)
	// Deduplication of entries in `processes`
	hasBeenCounted := make(map[uint]bool)

	for _, proc := range processes {
		if _, ok := hasBeenCounted[proc.ID()]; !ok {
			if quorum.Contains(proc) {
				count++
			}
		}
	}

	return count >= quorum.anyOf
}

// Contains checks whether a specific process is contained in the quorum.
func (quorum *Threshold) Contains(process process.Process) bool {
	return quorum.quorum.Contains(process)
}

// ContainsAny checks whether any of the listed processes is contained in the quorum.
func (quorum *Threshold) ContainsAny(processes []process.Process) bool {
	return quorum.quorum.ContainsAny(processes)
}
