package system

import (
	"gitlab.inf.unibe.ch/crypto/2023.asymmetric.consensus/asymmetric-quorums/pkg/failprone/explicit"
	"gitlab.inf.unibe.ch/crypto/2023.asymmetric.consensus/asymmetric-quorums/pkg/process"
)

// Symmetric is a failprone system, i.e. the collection of all of a process'
// failprone sets.
type Symmetric struct {
	failproneSets []explicit.Explicit
}

// NewSymmetric initializes a new symmetric failprone system.
func NewSymmetric(failproneSets ...explicit.Explicit) Symmetric {
	return Symmetric{failproneSets}
}

// CanHandle checks whether the failprone system can handle a set of
// processes being faulty.
//
// A failprone system can handle a set of processes being faulty if the set of
// faulty processes is a subset of any of its the failprone sets.
func (system Symmetric) CanHandle(faulty *process.Set) bool {
	for _, failproneSet := range system.failproneSets {
		if failproneSet.CanHandle(faulty) {
			return true
		}
	}

	return false
}

func (system Symmetric) String() string {
	out := "Symmetric{"

	for idx, set := range system.failproneSets {
		out += set.String()
		if idx != len(system.failproneSets)-1 {
			out += ", "
		}
	}

	out += "}"

	return out
}
