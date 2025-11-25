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
//
// TODO As it's implemented currently, a nested selector cannot contain the
// same selector multiple times. However, the actual formalism we use /can/ do
// so.
// Either move to a slice (should not make a big difference, except for
// .Equals() which becomes more expensive), or start doing fancy things where,
// if a `k-out-of-n` selector already exists, we turn it into a `2k-out-of-n`
// selector.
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
//
// This is a notion commonly encountered in e.g. quorum systems, where one
// wants to know whether a set of processes satisfies the predicate making it a
// quorum.
func (nested Nested) IsSatisfied(processes process.Set) bool {
	satisfied := 0

	for sel := range nested.inner.Items() {
		if sel.IsSatisfied(processes) {
			satisfied++
		}

		if satisfied >= nested.anyOf {
			return true
		}
	}

	return false
}

// Intersects returns true if the input set intersects all sets defined by the
// nested selector.
//
// A k-of-n nested selector intersects a set of processes if the set intersects
// at least (n - k + 1) of the inner selectors.
func (nested Nested) Intersects(processes process.Set) bool {
	intersectingInners := 0

	for inner := range nested.inner.Items() {
		if inner.Intersects(processes) {
			intersectingInners++
		}

		if intersectingInners >= nested.inner.Size()-nested.anyOf+1 {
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
	for inner := range nested.inner.Items() {
		innerStrings = append(innerStrings, inner.String())
	}

	return fmt.Sprintf("Nested[%d]{%s}", nested.anyOf, strings.Join(innerStrings, ", "))
}

// Expand expands the nested selector.
//
// The expansion of a nested selector is a set containing all subset of the
// selector's inner selectors of cardinality `nested.anyOf`.
func (nested Nested) Expand() set.Generic[Explicit] {
	// As a first step, expand all inner sets (potentially recursively), leading
	// to a single set.Generic[set.Generic[Explicit]].
	// As we'll require the actual processes, we'll extract the innermost
	// explicit selector's processes, leading to a set.Generic[set.Generic[process.Set]].
	flattenedInners := set.NewGeneric[set.Generic[process.Set]](set.GenericHasher[process.Set])

	for inner := range nested.inner.Items() {
		innerProcesses := set.NewGeneric(process.SetHasher)

		innerAsExplicits := inner.Expand()
		for explicit := range innerAsExplicits.Items() {
			innerProcesses.Add(explicit.processes)
		}

		flattenedInners.Add(*innerProcesses)
	}

	outProcs := set.NewGeneric(process.SetHasher)

	// The case of 1-out-of-n selectors is very common in e.g. the top level of
	// Stellar's quorum system specifications.
	// Handling these directly, rather than via PowersetSubsetOfSizeIterator:
	// - Speeds up processing of these systems a fair bit
	// - Prevents running into issues with sets of cardinality greater than 64,
	//   for which PowersetSubsetOfSizeIterator is not yet supported.
	if nested.anyOf == 1 {
		for inner := range flattenedInners.Items() {
			outProcs.InplaceUnion(&inner)
		}
	} else {
		// Now iterate over all possible combinations of `nested.anyOf` of our inner
		// (expanded) selectors.
		flattenedInners.PowersetSubsetOfSizeIterator(
			func(subset *set.Generic[set.Generic[process.Set]]) bool {

				// Perform cartesian union over the combination...
				cartesianUnion := process.SetCartesianUnion(subset.ItemSlice()...)

				// ... and add the resulting process sets to the output set.
				outProcs.InplaceUnion(&cartesianUnion)

				// Consume all elements
				return true
			},
			nested.anyOf,
		)
	}

	// Lastly, convert the set of process sets to a set of explicit selectors, to
	// conform with the interface.
	out := NewExplicitSet()
	for processSet := range outProcs.Items() {
		out.Add(NewExplicitFromProcessSet(processSet))
	}

	return out
}
