package system

import (
	"gitlab.inf.unibe.ch/crypto/2023.asymmetric.consensus/asymmetric-quorums/pkg/process"
	"gitlab.inf.unibe.ch/crypto/2023.asymmetric.consensus/asymmetric-quorums/pkg/selector"
	"gitlab.inf.unibe.ch/crypto/2023.asymmetric.consensus/asymmetric-quorums/pkg/set"
	"gitlab.inf.unibe.ch/crypto/2023.asymmetric.consensus/asymmetric-quorums/pkg/trie"
)

// ExplicitSymmetric is a failprone system, i.e. the collection of all of a process'
// failprone sets. It consists of solely explicit selectors.
type ExplicitSymmetric struct {
	FailproneSets set.Generic[selector.Explicit]
	failproneTrie trie.Trie
}

// NewExplicitSymmetric initializes a new symmetric failprone system.
func NewExplicitSymmetric(failproneSets ...selector.Explicit) ExplicitSymmetric {
	return NewExplicitSymmetricFromExplicitSet(selector.NewExplicitSet(failproneSets...))
}

// NewExplicitSymmetricFromExplicitSet initializes a new symmetric failprone system
// from an existing set of failprone sets.
func NewExplicitSymmetricFromExplicitSet(failproneSets set.Generic[selector.Explicit]) ExplicitSymmetric {
	// TODO ensure we can handle more than 64 processes
	failproneTrie := trie.New(1)
	// Populate trie with failprone sets
	it := failproneSets.Iterator()
	for it.Next() {
		processSet := it.Value().ProcessSet()
		bitmap := processSet.Inner().Bitmaps()
		failproneTrie.Insert(bitmap)
	}

	return ExplicitSymmetric{
		FailproneSets: failproneSets,
		failproneTrie: *failproneTrie,
	}
}

// CanHandle checks whether the failprone system can handle a set of
// processes being faulty.
//
// A failprone system can handle a set of processes being faulty if the set of
// faulty processes is a subset of any of its the failprone sets.
func (system *ExplicitSymmetric) CanHandle(faulty *process.Set) bool {
	faultyBitmap := faulty.Inner().Bitmaps()

	return system.failproneTrie.ContainsSupersetOf(faultyBitmap)

	// it := system.FailproneSets.Iterator()
	// for it.Next() {
	// 	failproneSet := it.Value()
	// 	if failproneSet.CanHandle(faulty) {
	// 		return true
	// 	}
	// }

	// return false
}

// Equal compares two explicit symmetric systems for equality.
func (system *ExplicitSymmetric) Equal(other *ExplicitSymmetric) bool {
	return system.FailproneSets.IsEqual(&other.FailproneSets)
}

func (system *ExplicitSymmetric) String() string {
	out := "ExplicitSymmetric{"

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
