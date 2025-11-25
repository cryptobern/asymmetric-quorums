package system

import (
	"gitlab.inf.unibe.ch/crypto/2023.asymmetric.consensus/asymmetric-quorums/pkg/selector"
	"gitlab.inf.unibe.ch/crypto/2023.asymmetric.consensus/asymmetric-quorums/pkg/set"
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
	FailproneSets set.Generic[selector.Selector]
}

// NewSymmetric initializes a new symmetric failprone system.
func NewSymmetric(failproneSets ...selector.Selector) Symmetric {
	sets := set.NewGeneric(selector.Hasher, failproneSets...)
	return Symmetric{*sets}
}

func (system Symmetric) String() string {
	out := "Symmetric{"

	idx := 0
	for set := range system.FailproneSets.Items() {
		out += set.String()
		if idx != system.FailproneSets.Size()-1 {
			out += ", "
		}

		idx++
	}

	out += "}"

	return out
}

// Equal compares two symmetric systems for equality.
func (system *Symmetric) Equal(other *Symmetric) bool {
	return system.FailproneSets.IsEqual(&other.FailproneSets)
}

// ToExplicit returns an equivalent explicit asymmetric failprone system.
func (system *Symmetric) ToExplicit() ExplicitSymmetric {
	explicitSets := selector.NewExplicitSet()

	for set := range system.FailproneSets.Items() {
		// Profiling showed that an in-place union here won't be beneficial,
		// as the underlying hashmap then has to grow repeatedly, killing what
		// performance is gained for having to allocate less memory.
		tmp := set.Expand()
		explicitSets = *explicitSets.Union(&tmp)
	}

	return NewExplicitSymmetricFromExplicitSet(explicitSets)
}
