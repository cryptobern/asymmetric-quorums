// Package nested allows representing nested failprone and quorum definitions.
package nested

import (
	"encoding/binary"
	"fmt"
	"hash"
	"hash/fnv"

	"gitlab.inf.unibe.ch/crypto/2023.asymmetric.consensus/asymmetric-quorums/pkg/failprone/explicit"
	"gitlab.inf.unibe.ch/crypto/2023.asymmetric.consensus/asymmetric-quorums/pkg/process"
	"gitlab.inf.unibe.ch/crypto/2023.asymmetric.consensus/asymmetric-quorums/pkg/set"
)

// Expandable is an interface for things which can be expanded into
// a set of explicit failprone sets.
type Expandable interface {
	// Expand expands the expandable into a failprone system consisting of
	// exclusively explicit sets.
	Expand() *explicit.Set

	// Hash hashes the expandable.
	Hash(hashFn hash.Hash64) uint64
}

// ExpandableHasher hashes types implementing the `Expandable` interface
func ExpandableHasher(item Expandable, hashFn hash.Hash64) uint64 {
	return item.Hash(hashFn)
}

// Nested allows representing arbitrarily nested failprone systems.
//
// The outmost layer is a k-out-of-n threshold selector. For its inner
// components it supports all of:
// - Explicit failprone sets (i.e. a set of processes)
// - Threshold failprone sets (i.e. a k-out-of-n threshold selector over a set of processes)
// - Other instances of `Nested`
type Nested struct {
	inner set.Generic[Expandable]
	anyOf int
}

// Hasher hashes `Nested` instances.
func Hasher(item Nested, hashFn hash.Hash64) uint64 {
	buf := make([]byte, 17)
	buf[0] = set.NestedDomainSeparation

	binary.LittleEndian.PutUint64(buf[1:9], uint64(item.anyOf))

	innerHash := set.GenericHasher(item.inner, fnv.New64())
	binary.LittleEndian.PutUint64(buf[9:17], innerHash)

	hashFn.Write(buf)

	return hashFn.Sum64()
}

// New creates a new nested failprone system.
//
// An error is returned if `anyOf` is larger than the number
// of contained elements.
func New(anyOf int, inner ...Expandable) (*Nested, error) {
	if anyOf > len(inner) {
		return &Nested{}, fmt.Errorf("anyOf (%d) cannot exceed number of inner elements (%d)", anyOf, len(inner))
	}

	return &Nested{*set.NewGeneric(ExpandableHasher, inner...), anyOf}, nil
}

// Expand recursively expands the nested system into a flat set of explicit sets.
func (nested *Nested) Expand() *explicit.Set {
	out := set.NewGeneric[process.Set](process.SetHasher)

	// First expand all our inner (potentially nested) sets, producing one flat
	// Set[Set[Explicit]].
	// As we require a Set[Set[Set[Process]]] for the cartesian union below, we
	// extract the `.processes` from each explicit set.
	flattendedInner := set.NewGeneric[set.Generic[process.Set]](set.GenericHasher[process.Set])
	for _, inner := range nested.inner.Items() {
		explicits := inner.Expand()

		explicitsProcesses := *set.NewGeneric[process.Set](process.SetHasher)
		for _, explicit := range explicits.Items() {
			tmp := explicit.ProcessSet()
			explicitsProcesses.Add(*tmp)
		}

		flattendedInner.Add(explicitsProcesses)
	}

	// The case of 1-out-of-n selectors is very common, due to e.g canonical failprone
	// systems constructed from Stellar-style quorum specifications.
	// Handling this case directly, rather than via PowersetSubsetOfSizeIterator, which
	// involves callbacks and bigints, speeds up expansion of large systems substantially.
	// For the Stellar config this amounts to a speedup of roughly -33%.
	if nested.anyOf == 1 {
		for _, inner := range flattendedInner.Items() {
			out.InplaceUnion(&inner)
		}
	} else {
		// Now iterate over all subsets of cardinality `nested.anyOf` of `flattendedInner`:
		flattendedInner.PowersetSubsetOfSizeIterator(
			func(subset *set.Generic[set.Generic[process.Set]]) bool {
				// CartesianUnion wants (and returns) pointers to its operands.
				subsets := make([]*set.Generic[process.Set], 0)
				items := subset.Items()
				for idx := 0; idx < len(items); idx++ {
					// We /must/ allocate item /in/ the loop
					// (rather than `for _, item := range items`) as otherwise the loop
					// variable gets reused and, as we take its address below, we'd end
					// up with a slice containing n times the same pointer (and thus value)...
					item := items[idx]
					subsets = append(subsets, &item)

				}

				// Calculate the cartesian union over the subset of cardinalitly `nested.anyOf`
				union := process.SetCartesianUnion(subsets...)

				// And add it to the output
				out.InplaceUnion(union)

				// Consume all elements
				return true
			},
			nested.anyOf)
	}

	// Explicit failprone system to return
	outExplicit := explicit.NewSetWithCapacity(out.Size())
	for _, processes := range out.Items() {
		outExplicit.Add(explicit.NewFromProcessSet(processes))
	}

	return outExplicit
}

// Hash hashes the nested instance.
func (nested *Nested) Hash(hashFn hash.Hash64) uint64 {
	return Hasher(*nested, hashFn)
}

// AnyOf returns the number of items which this selector will select at once.
func (nested *Nested) AnyOf() int {
	return nested.anyOf
}

// OutOf returns the number of items from which this selector can select.
func (nested *Nested) OutOf() int {
	return nested.inner.Size()
}

func (nested Nested) String() string {
	return fmt.Sprintf("Nested[%d]%s", nested.anyOf, nested.inner.String())
}

// Equal compares two instances of Nested for equality.
func (nested Nested) Equal(other *Nested) bool {
	if nested.anyOf != other.anyOf {
		return false
	}

	return nested.inner.IsEqual(&other.inner)
}
