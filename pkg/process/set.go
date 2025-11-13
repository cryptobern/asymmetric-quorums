package process

import (
	"encoding/binary"
	"encoding/json"
	"hash"
	"hash/fnv"
	"math"

	"gitlab.inf.unibe.ch/crypto/2023.asymmetric.consensus/asymmetric-quorums/pkg/set"
)

// SetCartesianUnion returns a new set which is the cartesian union of `a` and `b`.
//
// The cartesian union is the result of calculating the cartesian product of the two sets,
// followed by calculating the union of every two-tuple in the product.
//
// If `A` and `B` are sets of sets, then the cartesian union is equal to the following set:
// { (a \cup b) : a \in A, b \in B }
func SetCartesianUnion(sets ...*set.Generic[Set]) *set.Generic[Set] {
	product := sets[0].Items()

	for _, processSet := range sets[1:] {
		// We use a slice rather than the more natural set here, as this is a function
		// in the critical path, and newProduct is added to within an O(n^2) loop. Adding
		// to a slice is a fair bit cheaper than adding to a generic set.
		// It comes at the cost of temporarily introducing duplicates, which will be filtered
		// out at the end. The potentially increased memory usage due to duplicates is more
		// than offset by the memory saved by not having to hash a whole lot of process.Set instances.
		newProduct := make([]Set, 0, processSet.Size()*len(product))

		for _, setItem := range processSet.Items() {
			for _, productItem := range product {
				union := setItem.Union(&productItem)
				newProduct = append(newProduct, *union)
			}
		}

		product = newProduct
	}

	return set.NewGeneric[Set](SetHasher, product...)
}

// SetHasher hashes process sets.
func SetHasher(item Set, hashFn hash.Hash64) uint64 {
	buf := make([]byte, 9)
	buf[0] = set.ProcessSetDomainSeparation

	innerHash := set.BitmapHasher(item.inner, fnv.New64())
	binary.LittleEndian.PutUint64(buf[1:9], innerHash)

	hashFn.Write(buf)

	return hashFn.Sum64()
}

// Set is a set of processes.
//
// It is mostly a transparent wrapper around a `set.Bitmap` while providing an API
// allowing to work with [Process] instances.
type Set struct {
	inner set.Bitmap
}

// TODO tests for `process.Set` type

// NewSet initializes a new `Set`.
func NewSet(processes ...Process) *Set {
	// len(processes) is a lower bound for the capacity, as process IDs might not be sequential.
	set := set.NewBitmapWithCapacity(uint64(len(processes)))

	ids := make([]uint64, len(processes))
	for idx, proc := range processes {
		ids[idx] = uint64(proc.ID())
	}
	set.Add(ids...)

	return &Set{*set}
}

// NewFrozenSet initializes a new `Set` and marks it as read-only.
func NewFrozenSet(processes ...Process) *Set {
	processSet := NewSet(processes...)
	processSet.Freeze()

	return processSet
}

// NewSetWithCapacity intializes a new `Set` with a capacity hint.
func NewSetWithCapacity(_ int, processes ...Process) *Set {
	// TODO Fixme actually use capacity
	return NewSet(processes...)
}

// Clone creates an independent copy of the process set.
func (processSet *Set) Clone() *Set {
	clonedInner := processSet.inner.Clone()

	return &Set{*clonedInner}
}

// Inner provides direct access to the process set's underlying bitmap set.
//
// This should be treated as read-only access. If any changes are made, there are no
// guarantees as to the set's correct behaviour.
func (processSet *Set) Inner() *set.Bitmap {
	return &processSet.inner
}

// Add adds processes to the set.
func (processSet *Set) Add(processes ...Process) {
	for _, proc := range processes {
		processSet.inner.Add(uint64(proc.ID()))
	}
}

// AddIDs adds processes to the set using their IDs.
func (processSet *Set) AddIDs(ids ...ID) {
	for _, id := range ids {
		processSet.inner.Add(uint64(id))
	}
}

// Union calculates the union of `set` and `other`.
func (processSet *Set) Union(other *Set) *Set {
	inner := processSet.inner.Union(&other.inner)
	return &Set{*inner}
}

// InplaceUnion calculates the union of `set` and `other` in-place
// by modifying `set`.
func (processSet *Set) InplaceUnion(other *Set) {
	processSet.inner.InplaceUnion(&other.inner)
}

// Intersection calculates the intersection of `set` and `other`.
func (processSet *Set) Intersection(other *Set) *Set {
	inner := processSet.inner.Intersection(&other.inner)
	return &Set{*inner}
}

// IntersectionSize calculates the size of the intersection of `set` and `other`.
//
// This method does not require allocation of heap memory.
func (processSet *Set) IntersectionSize(other *Set) int {
	return processSet.inner.IntersectionSize(&other.inner)
}

// Difference calculates the difference of `set` and `other`.
func (processSet *Set) Difference(other *Set) *Set {
	inner := processSet.inner.Difference(&other.inner)
	return &Set{*inner}
}

// InplaceDifference calculates the difference of `set` and `other`
// in-place, by modifying `set`.
func (processSet *Set) InplaceDifference(other *Set) {
	processSet.inner.InplaceDifference(&other.inner)
}

// IsSubsetOf checks if `set` is a subset of `other`.
func (processSet *Set) IsSubsetOf(other *Set) bool {
	return processSet.inner.IsSubsetOf(&other.inner)
}

// Contains checks if `set` contains `process`.
func (processSet *Set) Contains(process Process) bool {
	return processSet.inner.Contains(uint64(process.ID()))
}

// IsEqual checks if `set` and `other` are equal.
func (processSet *Set) IsEqual(other *Set) bool {
	return processSet.inner.IsEqual(&other.inner)
}

// Wipe removes all processes from the set.
func (processSet *Set) Wipe() {
	processSet.inner.Wipe()
}

// Size returns the set's size.
func (processSet *Set) Size() int {
	return processSet.inner.Size()
}

// IsEmpty returns whether the set is empty.
func (processSet *Set) IsEmpty() bool {
	return processSet.inner.IsEmpty()
}

// Powerset calculates the powerset of `set`.
func (processSet *Set) Powerset() []Set {
	powersetLength := uint(math.Pow(2, float64(processSet.Size())))
	out := make([]Set, 0, powersetLength)

	collector := func(processIDSubset *set.Bitmap) bool {
		processSubset := Set{inner: *processIDSubset}

		out = append(out, processSubset)
		return true
	}
	processSet.inner.PowersetIterator(collector)

	return out
}

// PowersetIterator generates the subset of the powerset of `set`
// such that each element has the requested cardinality.
//
// Each element of the generated powerset is passed to `process`. Iteration continues
// as long as `process` returns `true`.
func (processSet *Set) PowersetIterator(process func(subset *Set) bool) {
	collector := func(processIDSubset *set.Bitmap) bool {
		processSubset := Set{inner: *processIDSubset}

		return process(&processSubset)
	}
	processSet.inner.PowersetIterator(collector)
}

// PowersetSubsetOfSizeIterator generates the subset of the powerset of `set`
// such that each element has the requested cardinality.
//
// Each element of the generated powerset is passed to `process`. Iteration continues
// as long as `process` returns `true`.
func (processSet *Set) PowersetSubsetOfSizeIterator(process func(subset *Set) bool, sizeFilter int) {
	collector := func(processIDSubset *set.Bitmap) bool {
		processSubset := Set{inner: *processIDSubset}

		return process(&processSubset)
	}
	processSet.inner.PowersetSubsetOfSizeIterator(collector, sizeFilter)
}

// Items returns processes contained in the set.
func (processSet *Set) Items() []Process {
	// TODO we might want to use a map to keep track of what used to be the actual
	// string-based pubkeys, rather than assuming them to be equal to the assigned
	// integer identifiers.
	out := make([]Process, processSet.Size())
	processIDs := processSet.inner.Items()

	for idx := 0; idx < len(out); idx++ {
		out[idx] = &TestProcess{ManualID: ID(processIDs[idx])}
	}

	return out
}

// ItemIDs returns the unique IDs of processes contained in the set.
func (processSet *Set) ItemIDs() []ID {
	out := make([]ID, 0, processSet.Size())
	for _, id := range processSet.inner.Items() {
		out = append(out, ID(id))
	}

	return out
}

func (processSet Set) String() string {
	return processSet.inner.String()
}

// MarshalJSON serializes the process set into a JSON string.
func (processSet Set) MarshalJSON() ([]byte, error) {
	return json.Marshal(processSet.ItemIDs())
}

// Freeze marks the process set as read-only.
//
// Any operation which would mutate a read-only process set will panic.
func (processSet *Set) Freeze() {
	processSet.inner.Freeze()
}

// Unfreeze marks a process set as read-write.
func (processSet *Set) Unfreeze() {
	processSet.inner.Unfreeze()
}

// IsFrozen checks whether the process set is read-only.
func (processSet *Set) IsFrozen() bool {
	return processSet.inner.IsFrozen()
}
