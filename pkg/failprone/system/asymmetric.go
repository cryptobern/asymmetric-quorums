package system

import (
	"gitlab.inf.unibe.ch/crypto/2023.asymmetric.consensus/asymmetric-quorums/pkg/process"
)

// Asymmetric is an asymmetric failprone system, i.e. the collection
// of all processes' failprone systems. It consists solely of explicit
// symmetric systems.
type Asymmetric map[process.ID]Symmetric

// Equal compares two asymmetric systems for equality.
func (asymmetric *Asymmetric) Equal(other *Asymmetric) bool {
	if len(*asymmetric) != len(*other) {
		return false
	}

	for key, system := range *asymmetric {
		otherSystem, ok := (*other)[key]
		if !ok {
			return false
		}

		if !system.Equal(&otherSystem) {
			return false
		}
	}

	return true
}

// ToExplicit returns an equivalent explicit asymmetric failprone system.
func (asymmetric *Asymmetric) ToExplicit() ExplicitAsymmetric {
	asymSystem := make(ExplicitAsymmetric)

	for id, symSystem := range *asymmetric {
		asymSystem[id] = symSystem.ToExplicit()
	}

	return asymSystem
}
