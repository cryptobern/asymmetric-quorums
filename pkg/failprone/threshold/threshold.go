// Package threshold provides types and methods for threshold (k-out-of-n)
// failprone system.
package threshold

import (
	"fmt"
	"strings"

	"gitlab.inf.unibe.ch/crypto/2023.asymmetric.consensus/asymmetric-quorums/pkg/process"
	"gitlab.inf.unibe.ch/crypto/2023.asymmetric.consensus/asymmetric-quorums/pkg/set"
)

// Threshold defines a k-out-of failprone system.
type Threshold struct {
	processes *process.Set
	anyOf     uint
}

// New creates a new threshold failprone system.
func New(anyOf uint, processes ...process.Process) Threshold {
	return Threshold{set.New(processes...), anyOf}
}

// CanHandle checks whether the failprone set can handle a set of
// processes being faulty.
//
// A threshold failprone set can handle a set of processes being faulty if the set of
// faulty processes is a subset of the failprone set of at most `anyOf` elements.
func (failprone Threshold) CanHandle(processes *process.Set) bool {
	// If any processes failed which we did not consider at all then we can't handle these.
	if !processes.IsSubsetOf(failprone.processes) {
		return false
	}

	// Otherwise we can handle them iff at most anyOf of our guesses failed.
	intersection := failprone.processes.Intersection(processes)
	return intersection.Size() <= int(failprone.anyOf)
}

func (failprone Threshold) String() string {
	processIDs := process.SortedStringIDs(failprone.processes.Items())

	return fmt.Sprintf("%d of: {%s}", failprone.anyOf, strings.Join(processIDs, ", "))
}
