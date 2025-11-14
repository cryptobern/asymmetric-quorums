package selector

import (
	"fmt"
	"hash"
	"strings"

	"gitlab.inf.unibe.ch/crypto/2023.asymmetric.consensus/asymmetric-quorums/pkg/process"
)

// Threshold is a predicate which enforces some number of processes to be
// present.
type Threshold struct {
	anyOf     int
	processes *process.Set
}

// NewThreshold creates a new threshold selector.
//
// An error is returned if anyOf is larger than the number of elements.
func NewThreshold(anyOf int, processes ...process.Process) (Threshold, error) {
	if anyOf > len(processes) {
		return Threshold{}, fmt.Errorf("anyOf (%d) cannot exceed number of inner elements (%d)", anyOf, len(processes))
	}

	return Threshold{anyOf, process.NewFrozenSet(processes...)}, nil
}

// IsSatisfied returns true if the input set intersects the selector's set in
// at least the required amount of processes.
func (threshold Threshold) IsSatisfied(processes process.Set) bool {
	return threshold.processes.IntersectionSize(&processes) >= threshold.anyOf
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
