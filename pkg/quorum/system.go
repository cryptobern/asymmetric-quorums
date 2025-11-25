package quorum

import (
	"gitlab.inf.unibe.ch/crypto/2023.asymmetric.consensus/asymmetric-quorums/pkg/process"
	"gitlab.inf.unibe.ch/crypto/2023.asymmetric.consensus/asymmetric-quorums/pkg/selector"
	"gitlab.inf.unibe.ch/crypto/2023.asymmetric.consensus/asymmetric-quorums/pkg/set"
)

// System is a set of quorums, with methods to interact with all of them.
type System struct {
	Quorums set.Generic[selector.Selector]
}

// NewSystem initializes a new symmetric quorum system.
func NewSystem(selectors ...selector.Selector) System {
	return System{*set.NewGeneric(selector.Hasher, selectors...)}
}

// IsQuorum checks whether the given set of processes constitutues a quorum of
// the quorum system.
//
// If the set of processes match multiple quorums of the system, no guarantee
// is made about which one is returned.
//
// The second parameter indicates whether this is the case. If it is true, the
// first parameter is the matching quorum.
func (system System) IsQuorum(processes process.Set) (selector.Selector, bool) {
	for quorum := range system.Quorums.Items() {
		if quorum.IsSatisfied(processes) {
			return quorum, true
		}
	}

	return nil, false
}

// IsKernel checks whether the given set of processes constitutes a kernel of
// the quorum system.
//
// A kernel is a set of processes which intersects every quorum of the system.
func (system System) IsKernel(processes process.Set) bool {
	// In order to be a kernel, it must intersect any set defined by any of the
	// system's selectors.

	for sel := range system.Quorums.Items() {
		if !sel.Intersects(processes) {
			return false
		}
	}

	return true
}
