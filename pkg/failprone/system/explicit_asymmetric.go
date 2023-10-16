package system

import "gitlab.inf.unibe.ch/crypto/2023.asymmetric.consensus/asymmetric-quorums/pkg/process"

// ExplicitAsymmetric is an asymmetric failprone system, i.e. the collection
// of all processes' failprone systems. It consists solely of explicit
// symmetric systems.
type ExplicitAsymmetric map[process.ID]ExplicitSymmetric

// Equal compares two explicit asymmetric systems for equality.
func (asymmetric *ExplicitAsymmetric) Equal(other *ExplicitAsymmetric) bool {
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
