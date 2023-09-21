// Package threshold provides types and methods for threshold quorums.
//
// In threshold quorums, processes which make up a quorum are defined as any subset of at least `anyOf` processes out of the set of total processes.
package threshold

import (
	"gitlab.inf.unibe.ch/crypto/2023.asymmetric.consensus/asymmetric-quorums/pkg/process"
	"gitlab.inf.unibe.ch/crypto/2023.asymmetric.consensus/asymmetric-quorums/pkg/set"
)

// Threshold defines a k-out-of quorum, which is fulfilled by any k out of the
// given set of processes.
type Threshold struct {
	processes *set.Set[process.Process]
	anyOf     uint
}

// New creates a new threshold quorum.
func New(processes []process.Process, anyOf uint) Threshold {
	return Threshold{set.New(processes...), anyOf}
}

// IsFulfilled checks whether an quorum is fulfilled by a set of processes.
//
// A set of processes fulfills a threshold quorum if at least `anyOf` of those processes are contained in the quorum's set of processes.
func (quorum *Threshold) IsFulfilled(processes *set.Set[process.Process]) bool {
	intersection := quorum.processes.Intersection(processes)
	return intersection.Size() >= int(quorum.anyOf)
}

// Contains checks whether a specific process is contained in the quorum.
func (quorum *Threshold) Contains(process process.Process) bool {
	return quorum.processes.Contains(process)
}

// ContainsAny checks whether any of the given processes is contained in the quorum.
func (quorum *Threshold) ContainsAny(processes ...process.Process) bool {
	for _, process := range processes {
		if quorum.processes.Contains(process) {
			return true
		}
	}

	return false
}
