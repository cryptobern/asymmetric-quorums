// Package explicit provides types and methods for explicit quorums.
//
// In explicit quorums, processes which make up a quorum are listed explicitly.
package explicit

import (
	"encoding/binary"
	"hash"
	"hash/fnv"

	"gitlab.inf.unibe.ch/crypto/2023.asymmetric.consensus/asymmetric-quorums/pkg/process"
	"gitlab.inf.unibe.ch/crypto/2023.asymmetric.consensus/asymmetric-quorums/pkg/set"
)

// Set is a set of explicit quorums.
type Set = set.Generic[Explicit]

// NewSet initializes a new `Set`.
func NewSet(quorums ...Explicit) *Set {
	return set.NewGeneric(Hasher, quorums...)
}

// Hasher hashes explicit quorum sets.
func Hasher(item Explicit, hashFn hash.Hash64) uint64 {
	buf := make([]byte, 9)
	buf[0] = set.QuorumExplicitDomainSeparation

	processesHash := set.GenericHasher[process.Process](*item.processes, fnv.New64())
	binary.LittleEndian.PutUint64(buf[1:9], processesHash)

	hashFn.Write(buf)

	return hashFn.Sum64()
}

// Explicit defines a quorum as an explicit set of processes.
type Explicit struct {
	processes *process.Set
}

// New creates a new explicit quorum.
func New(processes ...process.Process) Explicit {
	return Explicit{set.NewGeneric(process.Hasher, processes...)}
}

// IsFulfilled checks whether a quorum is fulfilled by a set of processes.
//
// A set of processes fulfills an explicit quorum if it is a superset of the explicit quorum.
func (quorum *Explicit) IsFulfilled(processes *process.Set) bool {
	return quorum.processes.IsSubsetOf(processes)
}

// Contains checks whether a specific process is contained in the quorum.
func (quorum *Explicit) Contains(process process.Process) bool {
	return quorum.processes.Contains(process)
}

// ContainsAny checks whether any of the given processes is contained in the quorum.
func (quorum *Explicit) ContainsAny(processes ...process.Process) bool {
	for _, proc := range processes {
		if quorum.processes.Contains(proc) {
			return true
		}
	}

	return false
}
