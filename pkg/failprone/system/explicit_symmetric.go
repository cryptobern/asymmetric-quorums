package system

import (
	"gitlab.inf.unibe.ch/crypto/2023.asymmetric.consensus/asymmetric-quorums/pkg/failprone/explicit"
	"gitlab.inf.unibe.ch/crypto/2023.asymmetric.consensus/asymmetric-quorums/pkg/process"
)

// ExplicitSymmetric is a failprone system, i.e. the collection of all of a process'
// failprone sets. It consists of solely explicit selectors.
type ExplicitSymmetric struct {
	FailproneSets []explicit.Explicit
}

// NewExplicitSymmetric initializes a new symmetric failprone system.
func NewExplicitSymmetric(failproneSets ...explicit.Explicit) ExplicitSymmetric {
	return ExplicitSymmetric{failproneSets}
}

// CanHandle checks whether the failprone system can handle a set of
// processes being faulty.
//
// A failprone system can handle a set of processes being faulty if the set of
// faulty processes is a subset of any of its the failprone sets.
func (system ExplicitSymmetric) CanHandle(faulty *process.Set) bool {
	for _, failproneSet := range system.FailproneSets {
		if failproneSet.CanHandle(faulty) {
			return true
		}
	}

	return false
}

func (system ExplicitSymmetric) String() string {
	out := "ExplicitSymmetric{"

	for idx, set := range system.FailproneSets {
		out += set.String()
		if idx != len(system.FailproneSets)-1 {
			out += ", "
		}
	}

	out += "}"

	return out
}
