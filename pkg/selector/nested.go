package selector

import (
	"fmt"
	"hash"
	"strings"

	"gitlab.inf.unibe.ch/crypto/2023.asymmetric.consensus/asymmetric-quorums/pkg/process"
	"gitlab.inf.unibe.ch/crypto/2023.asymmetric.consensus/asymmetric-quorums/pkg/set"
)

// Nested is a predicate which enforces that a minimum number of nested
// predicates hold.
type Nested struct {
	anyOf int
	inner Set
}

// NewNested creates a new nested selector.
//
// An error is returned if anyOf is larger than the number of elements.
func NewNested(anyOf int, inner ...Selector) (Nested, error) {
	if anyOf > len(inner) {
		return Nested{}, fmt.Errorf("anyOf (%d) cannot exceed number of inner elements (%d)", anyOf, len(inner))
	}

	return Nested{anyOf, NewSet(inner...)}, nil
}

// IsSatisfied returns true if at least anyOf of its inner predicates are
// satisfied by the input set.
func (nested Nested) IsSatisfied(processes process.Set) bool {
	satisfied := 0

	for _, sel := range nested.inner.Items() {
		if sel.IsSatisfied(processes) {
			satisfied++
		}

		if satisfied >= nested.anyOf {
			return true
		}
	}

	return false
}

// Equal compares two nested selectors for equality.
//
// Two selectors are equal if they contain the same set of inner selectors, and
// use the same threshold value.
func (nested Nested) Equal(other Nested) bool {
	if nested.anyOf != other.anyOf {
		return false
	}

	return nested.inner.IsEqual(&other.inner)
}

// Hash hashes the selector.
func (nested Nested) Hash(hashFn hash.Hash64) uint64 {
	return NestedHasher(nested, hashFn)
}

func (nested Nested) String() string {
	innerStrings := make([]string, 0, nested.inner.Size())
	for _, inner := range nested.inner.Items() {
		innerStrings = append(innerStrings, inner.String())
	}

	return fmt.Sprintf("Nested[%d]{%s}", nested.anyOf, strings.Join(innerStrings, ", "))
}

// Expand expands the nested selector.
//
// The expansion of a nested selector is a set containing all subset of the
// selector's inner selectors of cardinality `nested.anyOf`.
func (nested Nested) Expand() set.Generic[Explicit] {
	return NewExplicitSet()
}
