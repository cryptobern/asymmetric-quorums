// Package selector provides the abstract concept of a selector over a set of processes
//
// A selector is able to answer, for any set of processes, whether it is satisfied by that set.
package selector

import (
	"fmt"

	"gitlab.inf.unibe.ch/crypto/2023.asymmetric.consensus/asymmetric-quorums/pkg/process"
)

// Selector is an arbitrary predicate on sets of processes which answers, for
// any input set, whether it is satisfied by that set.
type Selector interface {
	// IsSatisfied returns whether the selector is satisfied by the set of processes.
	IsSatisfied(*process.Set) bool
	fmt.Stringer
}
