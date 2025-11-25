// Package selector provides the abstract concept of a selector over a set of processes
//
// A selector is able to answer, for any set of processes, whether it is satisfied by that set.
package selector

import (
	"fmt"
	"hash"

	"gitlab.inf.unibe.ch/crypto/2023.asymmetric.consensus/asymmetric-quorums/pkg/process"
	"gitlab.inf.unibe.ch/crypto/2023.asymmetric.consensus/asymmetric-quorums/pkg/set"
)

// Set is a set of selectors.
type Set = set.Generic[Selector]

// NewSet initializes a new `Set`.
func NewSet(inner ...Selector) Set {
	return *set.NewGeneric(Hasher, inner...)
}

// Selector is an arbitrary predicate on sets of processes which answers, for
// any input set, whether it is satisfied by that set.
type Selector interface {
	// IsSatisfied returns whether the selector is satisfied by the set of processes.
	IsSatisfied(process.Set) bool

	// Intersects returns whether all the sets defined by the selector intersect
	// the given set of processes.
	Intersects(process.Set) bool

	// Hash hashes the selector.
	Hash(hashFn hash.Hash64) uint64

	fmt.Stringer

	Expandable
}
