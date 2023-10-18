// Package set provides an implementation of mathematical sets.
package set

import (
	"fmt"
	"hash"
	"hash/fnv"
	"math"
	"math/bits"
	"strings"
)

// Generic is an implementation of a mathematical set atop a hash map.
//
// It supports any type of items, but requires the user to provide a method by
// which those items can be hashed.
//
// A set ensures uniqueness of its contents, and does not provide any ordering guarantees.
type Generic[T any] struct {
	items  map[uint64]T
	hash   hash.Hash64
	hasher ItemHasher[T]
}

// NewGeneric initializes a new set.
//
// If any items are passed as arguments, they are added to the constructed set.
func NewGeneric[T any](hasher ItemHasher[T], items ...T) *Generic[T] {
	return NewGenericWithCapacity(hasher, len(items), items...)
}

// NewGenericWithCapacity initializes a new set while providing a hint as to the
// expected number of items which will be contained.
//
// Importantly the provided capacity serves only as a capacity hint to the underlying
// map. There is no guarantee that this will avoid any susbequent resizing.
//
// See [New] for more details.
func NewGenericWithCapacity[T any](hasher ItemHasher[T], capacity int, items ...T) *Generic[T] {
	set := Generic[T]{
		items:  make(map[uint64]T, capacity),
		hash:   fnv.New64(),
		hasher: hasher,
	}

	// TODO: Can probably get rid of initial reset now?
	// Without the initial reset there were issues in unit tests.
	// Not sure where data was being written to the hash without a reset.
	set.hash.Reset()

	set.Add(items...)

	return &set
}

// Items returns a slice of all items contained in the set.
func (set *Generic[T]) Items() []T {
	items := make([]T, 0, len(set.items))

	for _, item := range set.items {
		items = append(items, item)
	}

	return items
}

// Size returns the number of items contained in the set.
func (set *Generic[T]) Size() int {
	return len(set.items)
}

// Add adds elements to the set.
func (set *Generic[T]) Add(items ...T) {
	for _, item := range items {
		hashValue := set.hashItem(item)
		set.directAdd(item, hashValue)
	}
}

// directAdd adds an element if its hash value is known already.
func (set *Generic[T]) directAdd(item T, hashValue uint64) {
	set.items[hashValue] = item
}

// Remove removes elements from the set.
func (set *Generic[T]) Remove(items ...T) {
	for _, item := range items {
		hashValue := set.hashItem(item)
		delete(set.items, hashValue)
	}
}

// Contains checks whether all elements are present in the set.
func (set *Generic[T]) Contains(items ...T) bool {
	for _, item := range items {
		hashValue := set.hashItem(item)
		_, ok := set.items[hashValue]

		if !ok {
			return false
		}
	}
	return true
}

// containsWithHash checks whether items for all the given hash values are present in the set.
func (set *Generic[T]) containsWithHash(hashValues ...uint64) bool {
	for _, hashValue := range hashValues {
		_, ok := set.items[hashValue]

		if !ok {
			return false
		}
	}

	return true
}

// Union returns a new set which is the union of `set` and `other`.
//
// An element is in the union of two sets if it is present in at least one of the two sets.
func (set *Generic[T]) Union(other *Generic[T]) *Generic[T] {
	// As an initial guess for the capacity we'll use the larger of the two.
	// This is a lower bound.
	capacity := set.Size()
	if other.Size() > capacity {
		capacity = other.Size()
	}

	out := NewGenericWithCapacity(set.hasher, capacity)

	for hashValue, item := range set.items {
		out.directAdd(item, hashValue)
	}

	for hashValue, item := range other.items {
		out.directAdd(item, hashValue)
	}

	return out
}

// Intersection returns a new set which is the intersection of `set` and `other`.
//
// An element is in the intersetion of two sets if it is present in both of the two sets.
func (set *Generic[T]) Intersection(other *Generic[T]) *Generic[T] {
	// As an initial guess for the capacity we'll use the smaller of the two.
	// This is an approximation, the accuracy of which will depend on how much
	// the two sets overlap.
	capacity := set.Size()
	if other.Size() < capacity {
		capacity = other.Size()
	}

	out := NewGenericWithCapacity(set.hasher, capacity)

	for hashValue, item := range set.items {
		if other.containsWithHash(hashValue) {
			out.directAdd(item, hashValue)
		}
	}

	return out
}

// Difference returns a new set which is the difference of `set` and `other`.
//
// An element is in the difference of sets `A` and `B` if it is present in `A`, but not in `B`.
func (set *Generic[T]) Difference(other *Generic[T]) *Generic[T] {
	// As an initial guess for the capacity we'll use the larger of the two.
	// This is an upper bound at the chance of wasting some memory.
	capacity := set.Size()
	if other.Size() > capacity {
		capacity = other.Size()
	}

	out := NewGenericWithCapacity(set.hasher, capacity)

	for hashValue, item := range set.items {
		if !other.containsWithHash(hashValue) {
			out.directAdd(item, hashValue)
		}
	}

	return out
}

// SymmetricDifference returns the symmetric difference of `set` and `other`.
//
// The symmetric difference of two sets consists of all elements contained in one,
// but not both, of the sets.
func (set *Generic[T]) SymmetricDifference(other *Generic[T]) *Generic[T] {
	// (A \cup B) \setminus (A \cap B)
	union := set.Union(other)
	intersection := set.Intersection(other)

	return union.Difference(intersection)
}

// IsSubsetOf returns whether `set` is a subset of `other`.
//
// Set `A` is a subset of set `B` if all elements of `A` are contained in `B`.
func (set *Generic[T]) IsSubsetOf(other *Generic[T]) bool {
	for hashValue := range set.items {
		if !other.containsWithHash(hashValue) {
			return false
		}
	}

	return true
}

// IsEqual returns whether `set` is equal to `other`.
//
// Set `A` is equal to set `B` if all items of `A` are contained in `B`, and all items of `B` are contained in `A`.
func (set *Generic[T]) IsEqual(other *Generic[T]) bool {
	if len(set.items) != len(other.items) {
		return false
	}

	// At this point lengths are equal, so we can just compare one's items with the other's.
	for hashValue := range set.items {
		if !other.containsWithHash(hashValue) {
			return false
		}
	}

	return true
}

// IsEmpty returns true if the set is empty.
func (set *Generic[T]) IsEmpty() bool {
	return len(set.items) == 0
}

// Powerset generates the powerset of `set`.
//
// The powerset of a set `A` is the set of all subsets of `A`.
func (set *Generic[T]) Powerset() *[]Generic[T] {
	// The returned value is a slice of sets, rather than the set of sets one might expect.
	// Reason is that one otherwise runs into an 'instantiation cycle' due to generics.
	// *Set[*Set[int]] is a legitmate type, but *Set[*Set[T]] is not.

	powersetLength := int(math.Pow(2, float64(len(set.items))))
	out := make([]Generic[T], 0, powersetLength)

	// We simply collect all elements. Mind that a closure captures its variables from scope.
	collector := func(subset *Generic[T]) bool {
		out = append(out, *subset)
		return true
	}
	set.PowersetIterator(collector)

	return &out
}

// PowersetIterator generates the powerset of `set`.
//
// Rather than returning the powerset as a slice, each element is passed to `process`.
// Generation of the powerset happens lazily, one element at a time. Generation continues
// as long as `process` returns true, and aborts the first time it returns false.
//
// If `cardinalityFilter` is not null, then only the subset of the powerset such that
// each element has the given cardinality is generated.
//
// See [Powerset] for more details.
func (set *Generic[T]) PowersetIterator(process func(subset *Generic[T]) bool) {
	set.PowersetSubsetOfSizeIterator(process, nil)
}

// PowersetSubsetOfSizeIterator generates the subset of the powerset of `set`
// such that each element has the requested cardinality.
//
// See [PowersetIterator] for more details.
func (set *Generic[T]) PowersetSubsetOfSizeIterator(process func(subset *Generic[T]) bool, sizeFilter *int) {
	powersetLength := uint(math.Pow(2, float64(len(set.items))))

	keys := make([]T, 0, len(set.items))
	for _, key := range set.items {
		keys = append(keys, key)
	}

	for subsetIdx := uint(0); subsetIdx < powersetLength; subsetIdx++ {
		if sizeFilter != nil && bits.OnesCount(subsetIdx) != *sizeFilter {
			continue
		}

		subset := NewGenericWithCapacity(set.hasher, bits.OnesCount(subsetIdx))

		for keyIdx, key := range keys {
			if isIthBitSet(subsetIdx, keyIdx) {
				subset.Add(key)
			}
		}

		cont := process(subset)
		if !cont {
			return
		}
	}
}

func (set Generic[T]) String() string {
	values := make([]string, set.Size())
	for idx, item := range set.Items() {
		// If our item happens to implement Stringer we'll use its .String()
		// method. Otherwise we pass it to fmt.Sprintf to do its thing.
		if itemStringer, ok := any(item).(fmt.Stringer); ok {
			values[idx] = itemStringer.String()
		} else {
			values[idx] = fmt.Sprintf("%v", item)

		}
	}

	return fmt.Sprintf("{%s}", strings.Join(values, ", "))
}

// hashItem hashes one of the set's items.
//
// It ensures that the set's hash function is reset after usage.
func (set *Generic[T]) hashItem(item T) uint64 {
	defer set.hash.Reset()

	return set.hasher(item, set.hash)
}

// isIthBitSet returns true if the `i`-th bit of `x` is set.
//
// Counting starts at 0, and on the side of the least-significant bit.
func isIthBitSet(x uint, i int) bool {
	mask := uint(1 << i)
	return (x & mask) != 0
}
