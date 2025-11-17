// Package q3checker provides methods to check the Q3 condition of a symmetric failprone system.
package q3checker

import (
	"log"

	"gitlab.inf.unibe.ch/crypto/2023.asymmetric.consensus/asymmetric-quorums/pkg/failprone/system"
	"gitlab.inf.unibe.ch/crypto/2023.asymmetric.consensus/asymmetric-quorums/pkg/process"
	"gitlab.inf.unibe.ch/crypto/2023.asymmetric.consensus/asymmetric-quorums/pkg/selector"
	"gitlab.inf.unibe.ch/crypto/2023.asymmetric.consensus/asymmetric-quorums/pkg/set"
)

// Check verifies whether the Q3 condition holds for the passed symmetric
// failprone system.
//
// The failprone set must be a subset of the universe.
func Check(universe process.Set, failprone system.ExplicitSymmetric) bool {
	f1Iter := failprone.FailproneSets.Iterator()
	for f1Iter.Next() {
		f2Iter := failprone.FailproneSets.Iterator()
		for f2Iter.Next() {
			f3Iter := failprone.FailproneSets.Iterator()
			for f3Iter.Next() {
				union := process.NewSet()
				f1Procs := f1Iter.Value().ProcessSet()
				f2Procs := f2Iter.Value().ProcessSet()
				f3Procs := f3Iter.Value().ProcessSet()
				union.InplaceUnion(&f1Procs)
				union.InplaceUnion(&f2Procs)
				union.InplaceUnion(&f3Procs)

				if union.IsEqual(&universe) {
					return false
				}
			}
		}
	}

	return true
}

// CheckAllPossibleFailproneSets enumerates all possible failprone sets one can
// form from the given universe, and checks which fulfill the B3 condition.
func CheckAllPossibleFailproneSets(universe process.Set) {
	universePowerset := set.NewGeneric[process.Set](process.SetHasher, universe.Powerset()...)
	log.Printf("Got powerset of universe: %s", universePowerset)

	b3Yes := 0
	largest := 0

	processor := func(subset *set.Generic[process.Set], _ uint) bool {
		explicitSets := make([]selector.Explicit, 0, subset.Size())
		setIt := subset.Iterator()
		for setIt.Next() {
			explicitSets = append(explicitSets, selector.NewExplicitFromProcessSet(setIt.Value()))
		}

		failproneSystem := system.NewExplicitSymmetric(explicitSets...)
		if Check(universe, failproneSystem) {
			b3Yes++
			if failproneSystem.FailproneSets.Size() > largest {
				largest = failproneSystem.FailproneSets.Size()
			}
		} else {
			// Skip anytyhing below
			return false
		}
		return true

	}
	universePowerset.WalkPowersetTree(processor)

	log.Printf("B3 held for %d failprone systems. Largest failprone system had %d elements.", b3Yes, largest)
}
