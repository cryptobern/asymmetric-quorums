// Package b3checker provides methods to check the B3 condition of an asymmetric failprone system.
package b3checker

import (
	"gitlab.inf.unibe.ch/crypto/2023.asymmetric.consensus/asymmetric-quorums/pkg/failprone/system"
	"gitlab.inf.unibe.ch/crypto/2023.asymmetric.consensus/asymmetric-quorums/pkg/process"
)

// Check verifies whether the B3 condition holds for the passed asymmetric
// failprone system.
//
// Every failprone set contained in the asymmetric failprone system must be a
// subset of the universe.
func Check(universe process.Set, asymmetricSystem system.ExplicitAsymmetric) bool {
	// These sets will be used, within the nested loops, with in-place set operations.
	// This prevents having to allocate a whole lot of new sets (and thus slices),
	// saving an enormous amount of allocations, a large amount of memory, and cutting
	// down on runtime as well.
	union := process.NewSet()
	difference := process.NewSet()

	for _, systemA := range asymmetricSystem {
		for _, systemB := range asymmetricSystem {
			for _, explicitA := range systemA.FailproneSets.Items() {
				setA := explicitA.ProcessSet()
				for _, explicitB := range systemB.FailproneSets.Items() {
					setB := explicitB.ProcessSet()

					// Consider all possible unions of one failprone set of
					// systemA and one set of systemB
					union.Wipe()
					union.InplaceUnion(&setA)
					union.InplaceUnion(&setB)

					// Set of processes needed to completely span the universe
					difference.Wipe()
					difference.InplaceUnion(&universe)
					difference.InplaceDifference(union)

					// See if there is a set in both symmetric systems which covers
					// the difference.
					for _, explicitA := range systemA.FailproneSets.Items() {
						setA := explicitA.ProcessSet()
						if !difference.IsSubsetOf(&setA) {
							// If setA already doesn't cover the difference then
							// there is no need to check further
							continue
						}

						for _, explicitB := range systemB.FailproneSets.Items() {
							setB := explicitB.ProcessSet()
							if difference.IsSubsetOf(&setB) {
								// Intersection of setA and setB covers the difference
								return false
							}
						}
					}
				}
			}

		}
	}

	return true
}
