package selector

import (
	"fmt"
	"hash"
	"strings"

	"gitlab.inf.unibe.ch/crypto/2023.asymmetric.consensus/asymmetric-quorums/pkg/process"
	"gitlab.inf.unibe.ch/crypto/2023.asymmetric.consensus/asymmetric-quorums/pkg/set"
)

// NewExplicitSet initializes a new set of explicit selectors.
func NewExplicitSet(items ...Explicit) set.Generic[Explicit] {
	return *set.NewGeneric(ExplicitHasher, items...)
}

// Explicit is a predicate which enforces a set of processes to be present.
type Explicit struct {
	processes process.Set
}

// NewExplicit creates a new explicit selector.
func NewExplicit(processes ...process.Process) Explicit {
	return Explicit{*process.NewFrozenSet(processes...)}
}

// IsSatisfied returns true if the input set is a superset of the required
// processes.
func (explicit Explicit) IsSatisfied(processes process.Set) bool {
	return explicit.processes.IsSubsetOf(&processes)
}

// Equal compares two explicit selectors for equality.
//
// Two selectors are equal if they contain the same set of processes.
func (explicit Explicit) Equal(other Explicit) bool {
	return explicit.processes.IsEqual(&other.processes)
}

// Hash hashes the selector.
func (explicit Explicit) Hash(hashFn hash.Hash64) uint64 {
	return ExplicitHasher(explicit, hashFn)
}

func (explicit Explicit) String() string {
	processIDs := process.SortedStringIDs(explicit.processes.Items())

	return fmt.Sprintf("Explicit{%s}", strings.Join(processIDs, ", "))
}

// Expand expands the explicit selector.
//
// The expansion of an explicit selector is a set containing a single item, the
// selector itself.
func (explicit Explicit) Expand() set.Generic[Explicit] {
	return NewExplicitSet(explicit)
}
