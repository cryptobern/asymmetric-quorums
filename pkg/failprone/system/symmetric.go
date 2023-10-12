package system

import (
	"gitlab.inf.unibe.ch/crypto/2023.asymmetric.consensus/asymmetric-quorums/pkg/failprone"
)

// Symmetric is a failprone system, i.e. the collection of all of a process'
// failprone sets.
//
// This system is generic in that it can contain arbitrarily deeply nested
// explicit and threshold selectors. As such it does not support any method
// to query whether it is able to handle a set of faulty processes.
//
// For a specific type of symmetric system which does support this, see
// [ExplicitSymmetric] instead.
type Symmetric struct {
	FailproneSets []failprone.Failprone
}

// NewSymmetric initializes a new symmetric failprone system.
func NewSymmetric(failproneSets ...failprone.Failprone) Symmetric {
	return Symmetric{failproneSets}
}

func (system Symmetric) String() string {
	out := "Symmetric{"

	for idx, set := range system.FailproneSets {
		out += set.String()
		if idx != len(system.FailproneSets)-1 {
			out += ", "
		}
	}

	out += "}"

	return out
}
