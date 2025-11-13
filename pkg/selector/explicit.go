package selector

import (
	"fmt"
	"strings"

	"gitlab.inf.unibe.ch/crypto/2023.asymmetric.consensus/asymmetric-quorums/pkg/process"
)

// Explicit is a predicate which enforces a set of processes to be present.
type Explicit struct {
	processes *process.Set
}

// NewExplicit creates a new explicit selector.
func NewExplicit(processes ...process.Process) Explicit {
	return Explicit{process.NewFrozenSet(processes...)}
}

// IsSatisfied returns true if the input set is a superset of the required
// processes.
func (explicit *Explicit) IsSatisfied(processes *process.Set) bool {
	return explicit.processes.IsSubsetOf(processes)
}

// Equal compares two explicit selectors for equality.
func (explicit *Explicit) Equal(other *Explicit) bool {
	return explicit.processes.IsEqual(other.processes)
}

func (explicit Explicit) String() string {
	processIDs := process.SortedStringIDs(explicit.processes.Items())

	return fmt.Sprintf("Explicit{%s}", strings.Join(processIDs, ", "))
}
