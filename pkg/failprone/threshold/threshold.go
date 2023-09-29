// Package threshold provides types and methods for threshold (k-out-of-n)
// failprone system.
package threshold

import (
	"encoding/binary"
	"fmt"
	"hash"
	"math/big"
	"strings"

	"gitlab.inf.unibe.ch/crypto/2023.asymmetric.consensus/asymmetric-quorums/pkg/failprone/explicit"
	"gitlab.inf.unibe.ch/crypto/2023.asymmetric.consensus/asymmetric-quorums/pkg/process"
	"gitlab.inf.unibe.ch/crypto/2023.asymmetric.consensus/asymmetric-quorums/pkg/set"
)

// Set is a set of threshold failprone sets.
type Set = set.Set[Threshold]

// NewSet initializes a new `Set`.
func NewSet(sets ...Threshold) *Set {
	return set.New(Hasher, sets...)
}

// Hasher hashes threshold failprone sets.
func Hasher(item Threshold, hashFn hash.Hash64) uint64 {
	panic("not implemented")
}

// Threshold defines a k-out-of failprone system.
type Threshold struct {
	processes *process.Set
	anyOf     int
}

// New creates a new threshold failprone system.
func New(anyOf int, processes ...process.Process) Threshold {
	return Threshold{set.New(process.Hasher, processes...), anyOf}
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
// See [failprone.Failprone] for more detail.
func (failprone Threshold) Expand() *set.Set[explicit.Explicit] {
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
	buf := make([]byte, 8)
	binary.LittleEndian.PutUint64(buf, uint64(failprone.anyOf))
	hashFn.Write(buf)

	// We only care about the side effect of writing to hashFn, not about
	// the set's hash value.
	set.Hasher(*failprone.processes, hashFn)

	return hashFn.Sum64()
}

func (failprone Threshold) String() string {
	processIDs := process.SortedStringIDs(failprone.processes.Items())

	return fmt.Sprintf("%d of: {%s}", failprone.anyOf, strings.Join(processIDs, ", "))
}
