// Package threshold provides types and methods for threshold (k-out-of-n)
// failprone system.
package threshold

import (
	"encoding/binary"
	"fmt"
	"hash"
	"hash/fnv"
	"math/big"
	"strings"

	"gitlab.inf.unibe.ch/crypto/2023.asymmetric.consensus/asymmetric-quorums/pkg/failprone/explicit"
	"gitlab.inf.unibe.ch/crypto/2023.asymmetric.consensus/asymmetric-quorums/pkg/process"
	"gitlab.inf.unibe.ch/crypto/2023.asymmetric.consensus/asymmetric-quorums/pkg/set"
)

// Set is a set of threshold failprone sets.
type Set = set.Generic[Threshold]

// NewSet initializes a new `Set`.
func NewSet(sets ...Threshold) *Set {
	return set.NewGeneric(Hasher, sets...)
}

// Hasher hashes threshold failprone sets.
func Hasher(item Threshold, hashFn hash.Hash64) uint64 {
	buf := make([]byte, 17)
	buf[0] = set.FailproneThresholdDomainSeparation

	binary.LittleEndian.PutUint64(buf[1:9], uint64(item.anyOf))

	processesHash := set.GenericHasher(*item.processes, fnv.New64())
	binary.LittleEndian.PutUint64(buf[9:17], processesHash)

	hashFn.Write(buf)

	return hashFn.Sum64()
}

// Threshold defines a k-out-of failprone system.
type Threshold struct {
	processes *process.Set
	anyOf     int
}

// New creates a new threshold failprone system.
//
// An error is returned if `anyOf` exceeds the number of contained processes.
func New(anyOf int, processes ...process.Process) (Threshold, error) {
	if anyOf > len(processes) {
		return Threshold{}, fmt.Errorf("anyOf (%d) cannot exceed number of inner processes (%d)", anyOf, len(processes))
	}

	return Threshold{set.NewGeneric(process.Hasher, processes...), anyOf}, nil
}

// CanHandle checks whether the failprone set can handle a set of
// processes being faulty.
//
// A threshold failprone set can handle a set of processes being faulty if the set of
// faulty processes is a subset of the failprone set of at most `anyOf` elements.
func (failprone Threshold) CanHandle(processes *process.Set) bool {
	// If any processes failed which we did not consider at all then we can't handle these.
	if !processes.IsSubsetOf(failprone.processes) {
		return false
	}

	// Otherwise we can handle them iff at most anyOf of our guesses failed.
	intersection := failprone.processes.Intersection(processes)
	return intersection.Size() <= int(failprone.anyOf)
}

// Expand expands the failprone set into a failprone system.
//
// Mind that a k-out-of-n threshold failprone set will be expanded
// into an explicit failprone system containing `binom(n, k)` sets,
// i.e. causing factorial growth.
//
// Panics if `binom(n, k)` does not fit into a signed 64-bit integer.
//
// See [failprone.Failprone] for more detail.
func (failprone Threshold) Expand() *explicit.Set {
	// There are binom(n, k) subsets of cardinality k of a set of cardinality n.
	var count big.Int
	count.Binomial(int64(failprone.processes.Size()), int64(failprone.anyOf))
	if !count.IsInt64() {
		panic(fmt.Sprintf("Error: Binom(%d, %d) exceeded int64 range", failprone.processes.Size(), failprone.anyOf))
	}

	out := make([]explicit.Explicit, 0, count.Int64())

	collector := func(subset *process.Set) bool {
		out = append(out, explicit.New(subset.Items()...))

		// Collect all subsets of appropriate cardinality
		return true
	}
	failprone.processes.PowersetSubsetOfSizeIterator(collector, &failprone.anyOf)

	return explicit.NewSet(out...)
}

// Hash hashes the threshold failprone set.
func (failprone Threshold) Hash(hashFn hash.Hash64) uint64 {
	return Hasher(failprone, hashFn)
}

func (failprone Threshold) String() string {
	processIDs := process.SortedStringIDs(failprone.processes.Items())

	return fmt.Sprintf("Threshold[%d]{%s}", failprone.anyOf, strings.Join(processIDs, ", "))
}

// Equal compares two instances of Threshold for equality.
func (failprone Threshold) Equal(other *Threshold) bool {
	if failprone.anyOf != other.anyOf {
		return false
	}

	return failprone.processes.IsEqual(other.processes)
}
