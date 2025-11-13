package selector

import (
	"fmt"
	"strings"

	"gitlab.inf.unibe.ch/crypto/2023.asymmetric.consensus/asymmetric-quorums/pkg/process"
)

// Nested is a predicate which enforces that a minimum number of nested
// predicates hold.
type Nested struct {
	anyOf int
	inner []Selector
}

// NewNested creates a new nested selector.
//
// An error is returned if anyOf is larger than the number of elements.
func NewNested(anyOf int, inner ...Selector) (Nested, error) {
	if anyOf > len(inner) {
		return Nested{}, fmt.Errorf("anyOf (%d) cannot exceed number of inner elements (%d)", anyOf, len(inner))
	}

	return Nested{anyOf, inner}, nil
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

func (nested Nested) String() string {
	innerStrings := make([]string, 0, len(nested.inner))
	for _, inner := range nested.inner {
		innerStrings = append(innerStrings, inner.String())
	}

	return fmt.Sprintf("Nested[%d]{%s}", nested.anyOf, strings.Join(innerStrings, ", "))
}
