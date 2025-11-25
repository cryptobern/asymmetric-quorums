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

// NewExplicit creates a new explicit selector from a set of processes.
func NewExplicit(processes ...process.Process) Explicit {
	return Explicit{*process.NewFrozenSet(processes...)}
}

// NewExplicitFromProcessSet creates a new explicit selector from an existing
// process set.
func NewExplicitFromProcessSet(set process.Set) Explicit {
	return Explicit{set}
}

// IsSatisfied returns true if the input set is a superset of the required
// processes.
func (explicit Explicit) IsSatisfied(processes process.Set) bool {
	return explicit.processes.IsSubsetOf(&processes)
}

// Intersects returns true if the input set intersects the selector's sets of
// processes.
func (explicit Explicit) Intersects(processes process.Set) bool {
	return processes.IntersectionSize(&explicit.processes) > 0
}

// ProcessSet returns a copy of the set of processes underlying the explicit
// selectors.
func (explicit Explicit) ProcessSet() process.Set {
	return *explicit.processes.Clone()
}

// ProcessSetRef returns a **pointer** to the set of processes underlying the
// explicit selectors.
//
// This must be treated as read-only access. If any changes are made to this
// set, no guarantees are made as to the selector's correct operations.
func (explicit Explicit) ProcessSetRef() *process.Set {
	return &explicit.processes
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
