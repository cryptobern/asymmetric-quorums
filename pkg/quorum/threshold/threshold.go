// Package threshold provides types and methods for threshold quorums.
//
// In threshold quorums, processes which make up a quorum are defined as any
// subset of at least `anyOf` processes out of the set of total processes.
package threshold

import (
	"encoding/binary"
	"fmt"
	"hash"
	"hash/fnv"

	"gitlab.inf.unibe.ch/crypto/2023.asymmetric.consensus/asymmetric-quorums/pkg/process"
	"gitlab.inf.unibe.ch/crypto/2023.asymmetric.consensus/asymmetric-quorums/pkg/set"
)

// Set is a set of threshold quorums.
type Set = set.Generic[Threshold]

// NewSet initializes a new `Set`.
func NewSet(quorums ...Threshold) *Set {
	return set.NewGeneric(Hasher, quorums...)
}

// Hasher hashes threshold quorums.
func Hasher(item Threshold, hashFn hash.Hash64) uint64 {
	buf := make([]byte, 17)
	buf[0] = set.QuorumThresholdDomainSeparation

	binary.LittleEndian.PutUint64(buf[1:9], uint64(item.anyOf))

	processesHash := process.SetHasher(*item.processes, fnv.New64())
	binary.LittleEndian.PutUint64(buf[9:17], processesHash)

	hashFn.Write(buf)

	return hashFn.Sum64()
}

// Threshold defines a k-out-of quorum, which is fulfilled by any k out of the
// given set of processes.
type Threshold struct {
	processes *process.Set
	anyOf     int
}

// New creates a new threshold quorum.
func New(anyOf int, processes ...process.Process) (Threshold, error) {
	if anyOf > len(processes) {
		return Threshold{}, fmt.Errorf("anyOf (%d) cannot exceed number of inner processes (%d)", anyOf, len(processes))
	}

	return Threshold{process.NewFrozenSet(processes...), anyOf}, nil
}

// IsFulfilled checks whether an quorum is fulfilled by a set of processes.
//
// A set of processes fulfills a threshold quorum if at least `anyOf` of
// those processes are contained in the quorum's set of processes.
func (quorum *Threshold) IsFulfilled(processes *process.Set) bool {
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
