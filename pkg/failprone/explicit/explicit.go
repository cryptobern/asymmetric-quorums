// Package explicit provides types and methods for explicit failprone sets.
package explicit

import (
	"encoding/binary"
	"fmt"
	"hash"
	"hash/fnv"
	"strings"

	"gitlab.inf.unibe.ch/crypto/2023.asymmetric.consensus/asymmetric-quorums/pkg/process"
	"gitlab.inf.unibe.ch/crypto/2023.asymmetric.consensus/asymmetric-quorums/pkg/set"
)

// Set is a set of explicit failprone sets.
type Set = set.Generic[Explicit]

// NewSet initializes a new `Set`.
func NewSet(sets ...Explicit) *Set {
	foo := set.NewGeneric(Hasher, sets...)
	return foo
}

// NewSetWithCapacity initializes a new `Set` with a capacity hint.
func NewSetWithCapacity(capacity int) *Set {
	return set.NewGenericWithCapacity(Hasher, capacity)
}

// Hasher hashes explicit failprone sets.
func Hasher(item Explicit, hashFn hash.Hash64) uint64 {
	buf := make([]byte, 9)
	buf[0] = set.FailproneExplicitDomainSeparation

	processesHash := process.SetHasher(*item.processes, fnv.New64())
	binary.LittleEndian.PutUint64(buf[1:9], processesHash)

	hashFn.Write(buf)

	return hashFn.Sum64()
}

// Explicit defines a failprone set as an explicit set of processes.
type Explicit struct {
	processes *process.Set
}

// New creates a new explicit failprone set.
func New(processes ...process.Process) Explicit {
	return Explicit{process.NewFrozenSet(processes...)}
}

// NewFromProcessSet creates a new explicit failprone set from an existing process set.
func NewFromProcessSet(set process.Set) Explicit {
	set.Freeze()
	return Explicit{&set}
}

// CanHandle checks whether the failprone set can handle a set of
// processes being faulty.
//
// A failprone set can handle a set of processes being faulty if the set of
// faulty processes is a subset of the failprone set.
func (failprone Explicit) CanHandle(faulty *process.Set) bool {
	return faulty.IsSubsetOf(failprone.processes)
}

// Expand expands the failprone set into a failprone system.
//
// See [failprone.Failprone] for more detail.
func (failprone Explicit) Expand() *Set {
	return NewSet(failprone)
}

// Hash hashes the explicit set
func (failprone Explicit) Hash(hashFn hash.Hash64) uint64 {
	return Hasher(failprone, hashFn)
}

// ProcessSet returns the set of processes making up the explicit failprone set.
//
// Mind that this returns a pointer. Making changes to this set will change the
// explicit failprone set.
func (failprone Explicit) ProcessSet() *process.Set {
	return failprone.processes
}

func (failprone Explicit) String() string {
	processIDs := process.SortedStringIDs(failprone.processes.Items())

	return fmt.Sprintf("Explicit{%s}", strings.Join(processIDs, ", "))
}

// Equal compares two explicit selectors for equality.
func (failprone Explicit) Equal(other Explicit) bool {
	return failprone.processes.IsEqual(other.processes)
}
