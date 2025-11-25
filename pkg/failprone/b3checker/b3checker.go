// Package b3checker provides methods to check the B3 condition of an asymmetric failprone system.
package b3checker

import (
	"gitlab.inf.unibe.ch/crypto/2023.asymmetric.consensus/asymmetric-quorums/pkg/failprone/system"
	"gitlab.inf.unibe.ch/crypto/2023.asymmetric.consensus/asymmetric-quorums/pkg/process"
	"gitlab.inf.unibe.ch/crypto/2023.asymmetric.consensus/asymmetric-quorums/pkg/selector"
)

// B3Violation represents a violation of the B3 condition.
//
// ProcessOne and ProcessTwo are the process IDs of the two processes `P_i`,
// `P_j` with whose failprone sets a violation could be fabricated.
// Specifically, it holds that:
// `UnionSets[0] \cup UnionSets[1] \cup (IntersectionSets[0] \cap IntersectionSets[1]) = Universe`
//
// For both UnionSets and IntersectionSets, the failprone set at index 0 is the
// one of ProcessOne, and the one at index 1 the one of ProcessTwo.
type B3Violation struct {
	ProcessOne       process.ID
	ProcessTwo       process.ID
	UnionSets        []*process.Set
	IntersectionSets []*process.Set
}

// Check verifies whether the B3 condition holds for the passed asymmetric
// failprone system.
//
// The second return value contains the details of which failprone sets of
// which process violated the failprone system.
//
// Every failprone set contained in the asymmetric failprone system must be a
// subset of the universe.
func Check(universe process.Set, asymmetricSystem system.ExplicitAsymmetric) (bool, *B3Violation) {
	// These sets will be used, within the nested loops, with in-place set operations.
	// This prevents having to allocate a whole lot of new sets (and thus slices),
	// saving an enormous amount of allocations, a large amount of memory, and cutting
	// down on runtime as well.
	union := process.NewSet()
	difference := process.NewSet()

	// Within the loop over every two-tuple of asymmetric systems, there are
	// four nested loops iterating over the various symmetric failprone systems
	// of the asymmetric failprone systems.
	//
	// Each of these loops will call .Items() on the respective asymmetric failprone system.
	// Thus, with `n` asymmetric failprone systems, there will be O(n^4) calls to .Items().
	//
	// This is a /lot/ of allocations and a lot of CPU time spent, as iterating over asymmetric
	// systems requires iterating over a hashmap, which is slow.
	// Thus, we work with a cache such that each asymmetric system's .Items() is called once only.

	// We also keep track of which entry in the slice is which process'
	// system, so we can report on it in case of a violation.
	asymmetricSystemProcessIDs := make([]process.ID, 0, len(asymmetricSystem))

	asymmetricSystemFailproneSets := make([][]selector.Explicit, 0, len(asymmetricSystem))
	for id, system := range asymmetricSystem {
		asymmetricSystemFailproneSets = append(asymmetricSystemFailproneSets, system.FailproneSets.ItemSlice())
		asymmetricSystemProcessIDs = append(asymmetricSystemProcessIDs, id)
	}

	// There is no need to check all n^2 combinations of the cartesian product of
	// asymmetricFailproneSystem with itself, as that would a) check every combination
	// twice and b) check each set against itself.
	for i := 0; i < len(asymmetricSystemFailproneSets); i++ {
		systemAFailproneSets := asymmetricSystemFailproneSets[i]
		for j := i + 1; j < len(asymmetricSystemFailproneSets); j++ {
			systemBFailproneSets := asymmetricSystemFailproneSets[j]

			// Importantly, here we do need to check all n^2 combinations, as systemAFailproneSets and
			// systemBFailproneSets are two different sets.
			for _, explicitAUnion := range systemAFailproneSets {
				setAUnion := explicitAUnion.ProcessSetRef()

				for _, explicitBUnion := range systemBFailproneSets {
					setBUnion := explicitBUnion.ProcessSetRef()

					// Consider all possible unions of one failprone set of
					// systemA and one set of systemB
					union.Wipe()
					union.InplaceUnion(setAUnion)
					union.InplaceUnion(setBUnion)

					// Calculate the set of processes which is needed to
					// completely span the universe in conjunction with the
					// union from above.
					difference.Wipe()
					difference.InplaceUnion(&universe)
					difference.InplaceDifference(union)

					// See if there is a set in both symmetric systems which covers
					// the difference.
					for _, explicitAIntersection := range systemAFailproneSets {
						setAIntersection := explicitAIntersection.ProcessSetRef()
						if !difference.IsSubsetOf(setAIntersection) {
							// If setA already doesn't cover the difference then
							// there is no need to check further
							continue
						}

						for _, explicitBIntersection := range systemBFailproneSets {
							setBIntersection := explicitBIntersection.ProcessSetRef()
							if difference.IsSubsetOf(setBIntersection) {
								// This is a struct which leaves our function, so we'll clone
								// the bitmaps we used, rather than leaking their pointers.
								violation := B3Violation{
									ProcessOne:       asymmetricSystemProcessIDs[i],
									ProcessTwo:       asymmetricSystemProcessIDs[j],
									UnionSets:        []*process.Set{setAUnion.Clone(), setBUnion.Clone()},
									IntersectionSets: []*process.Set{setAIntersection.Clone(), setBIntersection.Clone()},
								}
								// fmt.Printf("Following sets of processes %d and %d cover the universe:\n\tUnion of %s and %s\n\tIntersection of %s and %s\n", i, j, setAUnion, setBUnion, setAIntersection, setBIntersection)
								// Intersection of setA and setB covers the difference
								return false, &violation
							}
						}
					}
				}
			}

		}
	}

	return true, nil
}
