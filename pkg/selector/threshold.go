package selector

import (
	"fmt"
	"hash"
	"math/big"
	"strings"

	"gitlab.inf.unibe.ch/crypto/2023.asymmetric.consensus/asymmetric-quorums/pkg/process"
	"gitlab.inf.unibe.ch/crypto/2023.asymmetric.consensus/asymmetric-quorums/pkg/set"
)

// NewThresholdSet initializes a new set of explicit selectors.
func NewThresholdSet(items ...Threshold) set.Generic[Threshold] {
	return *set.NewGeneric(ThresholdHasher, items...)
}

// Threshold is a predicate which enforces some number of processes to be
// present.
type Threshold struct {
	anyOf     int
	processes *process.Set
}

// NewThreshold creates a new threshold selector.
//
// An error is returned if anyOf is larger than the number of elements, or less
// than one.
func NewThreshold(anyOf int, processes ...process.Process) (Threshold, error) {
	if anyOf > len(processes) {
		return Threshold{}, fmt.Errorf("anyOf (%d) cannot exceed number of inner elements (%d)", anyOf, len(processes))
	}

	if anyOf < 1 {
		return Threshold{}, fmt.Errorf("anyOf (%d) must be at least one", anyOf)
	}

	return Threshold{anyOf, process.NewFrozenSet(processes...)}, nil
}

// IsSatisfied returns true if the input set intersects the selector's set in
// at least the required amount of processes.
func (threshold Threshold) IsSatisfied(processes process.Set) bool {
	return threshold.processes.IntersectionSize(&processes) >= threshold.anyOf
}

// Intersects returns true if the input set intersects all sets defined by the
// threshold selector.
//
// A k-of-n threshold selector intersects a set of processes if their
// intersection has cardinality at least (n - k + 1).
func (threshold Threshold) Intersects(processes process.Set) bool {
	return processes.IntersectionSize(threshold.processes) >= threshold.processes.Size()-threshold.anyOf+1
}

// Equal compares two threshold selectors for equality.
//
// Two selectors are equal if they contain the same set of processes, and use
// the same threshold value.
func (threshold Threshold) Equal(other Threshold) bool {
	if threshold.anyOf != other.anyOf {
		return false
	}

	return threshold.processes.IsEqual(other.processes)
}

// Hash hashes the selector.
func (threshold Threshold) Hash(hashFn hash.Hash64) uint64 {
	return ThresholdHasher(threshold, hashFn)
}

func (threshold Threshold) String() string {
	processIDs := process.SortedStringIDs(threshold.processes.Items())
	return fmt.Sprintf("Threshold[%d]{%s}", threshold.anyOf, strings.Join(processIDs, ", "))
}

// Expand expands the threshold selector.
//
// The expansion of a threshold selector is a set containing all subset of the
// selector's processes of cardinality `threshold.anyOf`.
func (threshold Threshold) Expand() set.Generic[Explicit] {
	// There are binom(n, k) subsets of cardinality k of a set of cardinality n.
	var count big.Int
	count.Binomial(int64(threshold.processes.Size()), int64(threshold.anyOf))
	if !count.IsInt64() {
		panic(fmt.Sprintf("Error expanding threshold selector: Binom(%d, %d) exceeded int64 range", threshold.processes.Size(), threshold.anyOf))
	}

	out := NewExplicitSet()
	collector := func(subset *process.Set) bool {
		out.Add(Explicit{*subset})

		// Collect all subsets of appropriate cardinality
		return true
	}
	threshold.processes.PowersetSubsetOfSizeIterator(collector, threshold.anyOf)

	return out
}
