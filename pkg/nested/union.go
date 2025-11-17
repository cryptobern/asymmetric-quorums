// Package nested contains a not-yet-migrated implementation of 'union' nested failprone selectors.
package nested

import (
// "encoding/binary"
// "fmt"
// "hash"
// "hash/fnv"

// "gitlab.inf.unibe.ch/crypto/2023.asymmetric.consensus/asymmetric-quorums/pkg/process"
// "gitlab.inf.unibe.ch/crypto/2023.asymmetric.consensus/asymmetric-quorums/pkg/set"
)

// Union allows combining any number of (expandable) failprone systems into a
// union-of-all failprone system.
//
// Essentially it is a k-out-of-k threshold selector, where each component gets
// to be picked only once. It is equivalent to calculating the cartesian union
// of the contained failprone systems.
type Union struct {
	// inner set.Generic[Expandable]
}

// // UnionHasher hashes `Union` instances.
// func UnionHasher(item Union, hashFn hash.Hash64) uint64 {
// 	buf := make([]byte, 9)
// 	buf[0] = set.NestedUnionDomainSeparation
//
// 	innerHash := set.GenericHasher(item.inner, fnv.New64())
// 	binary.LittleEndian.PutUint64(buf[1:9], innerHash)
//
// 	hashFn.Write(buf)
//
// 	return hashFn.Sum64()
// }
//
// // NewUnion creates a new union failprone system.
// func NewUnion(inner ...Expandable) *Union {
// 	return &Union{*set.NewGeneric(ExpandableHasher, inner...)}
// }
//
// // Expand recursively expands the nested union system into a flat set of explicit sets.
// func (union *Union) Expand() *explicit.Set {
// 	// First expand all our inner (potentially nested) sets, producing one flat
// 	// Set[Set[Explicit]].
// 	// As we require a Set[Set[Set[Process]]] for the cartesian union below, we
// 	// extract the `.processes` from each explicit set.
// 	flattenedInner := make([]set.Generic[process.Set], 0, 0)
// 	for _, inner := range union.inner.Items() {
// 		explicits := inner.Expand()
//
// 		explicitsProcesses := *set.NewGeneric(process.SetHasher)
// 		for _, explicit := range explicits.Items() {
// 			tmp := explicit.ProcessSet()
// 			explicitsProcesses.Add(*tmp)
// 		}
//
// 		flattenedInner = append(flattenedInner, explicitsProcesses)
// 	}
//
// 	out := process.SetCartesianUnion(flattenedInner...)
//
// 	// Explicit failprone system to return
// 	outExplicit := explicit.NewSetWithCapacity(out.Size())
// 	for _, processes := range out.Items() {
// 		outExplicit.Add(explicit.NewFromProcessSet(processes))
// 	}
//
// 	return outExplicit
// }
//
// // Hash hashes the union instance.
// func (union *Union) Hash(hashFn hash.Hash64) uint64 {
// 	return UnionHasher(*union, hashFn)
// }
//
// func (union Union) String() string {
// 	return fmt.Sprintf("Union%s", union.inner.String())
// }
//
// // Equal compares two instances of Union for equality.
// func (union Union) Equal(other *Union) bool {
// 	return union.inner.IsEqual(&other.inner)
// }
