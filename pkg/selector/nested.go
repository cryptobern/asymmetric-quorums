package selector

import "gitlab.inf.unibe.ch/crypto/2023.asymmetric.consensus/asymmetric-quorums/pkg/process"

// Nested is a predicate which enforces that a minimum number of nested
// predicates hold.
type Nested struct {
	anyOf int
	inner []Selector
}

// NewNested creates a new nested selector.
func NewNested(anyOf int, inner ...Selector) Nested {
	return Nested{anyOf, inner}
}

// IsSatisfied returns true if at least anyOf of its inner predicates are
// satisfied by the input set.
func (nested *Nested) IsSatisfied(processes *process.Set) bool {
	satisfied := 0

	for _, sel := range nested.inner {
		if sel.IsSatisfied(processes) {
			satisfied++
		}

		if satisfied >= nested.anyOf {
			return true
		}
	}

	return false
}
