// Package set provides an implementation of mathematical sets.
package set

import (
	"encoding/json"
	"fmt"
	"hash"
	"hash/fnv"
	"iter"
	"math"
	"math/big"
	"math/bits"
	"strings"

	"gitlab.inf.unibe.ch/crypto/2023.asymmetric.consensus/asymmetric-quorums/pkg/doublylinkedlist"
	"gitlab.inf.unibe.ch/crypto/2023.asymmetric.consensus/asymmetric-quorums/pkg/stack"
)

// Generic is an implementation of a mathematical set atop a hash map.
//
// It supports any type of items, but requires the user to provide a method by
// which those items can be hashed.
//
// A set ensures uniqueness of its contents. This implementation sacrifice some
// performance (50% to 80%) of set operations (union, difference, intersections)
// in order to provide a guaranteed iteration order, as well as much-improved
// (-80%) performance when iterating over its items.
type Generic[T any] struct {
	lookup map[uint64]doublylinkedlist.Iterator[T]
	items  doublylinkedlist.DoublyLinkedList[T]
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
		lookup: make(map[uint64]doublylinkedlist.Iterator[T], capacity),
		items:  doublylinkedlist.New[T](),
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

// Clone todo including tests
func (set *Generic[T]) Clone() *Generic[T] {
	out := NewGenericWithCapacity[T](set.hasher, set.Size())

	itemIter := set.items.Iterator()
	for itemIter.Next() {
		// This isn't really a deep clone, so will fail if we have nested sets...
		out.Add(itemIter.Value())
	}

	return out
}

func (set *Generic[T]) Items() iter.Seq[T] {
	it := set.items.Iterator()

	return func(yield func(T) bool) {
		for it.Next() {
			if !yield(it.Value()) {
				return
			}
		}
	}
}

// ItemSlice returns a slice of all items contained in the set.
func (set *Generic[T]) ItemSlice() []T {
	items := make([]T, 0, len(set.lookup))
	for item := range set.Items() {
		items = append(items, item)
	}

	return items
}

// Iterator returns a stateful iterator which can be used to iterate over items.
//
// See [doublylinkedlist.Iterator] for more information.
func (set *Generic[T]) Iterator() doublylinkedlist.Iterator[T] {
	return set.items.Iterator()
}

// Size returns the number of items contained in the set.
func (set *Generic[T]) Size() int {
	return len(set.lookup)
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
	if _, ok := set.lookup[hashValue]; !ok {
		// Only add item to doubly linked list if it does not exist yet
		it := set.items.Append(item)
		set.lookup[hashValue] = it
	}
}

// Wipe removes all elements from the set.
//
// This is more efficient than calling .Remove() on every item.
// Not all allocated memory will be freed, to prevent subsequent reallocations.
func (set *Generic[T]) Wipe() {
	// Items stored in previous linked list will be garbgage-collected.
	// Cannot reasonably reuse this memory range
	set.items = doublylinkedlist.New[T]()

	for hashValue := range set.lookup {
		delete(set.lookup, hashValue)
	}
}

// Remove removes elements from the set.
func (set *Generic[T]) Remove(items ...T) {
	for _, item := range items {
		hashValue := set.hashItem(item)

		if it, ok := set.lookup[hashValue]; ok {
			it.Remove()
		}
		delete(set.lookup, hashValue)
	}
}

// Contains checks whether all elements are present in the set.
func (set *Generic[T]) Contains(items ...T) bool {
	for _, item := range items {
		hashValue := set.hashItem(item)
		_, ok := set.lookup[hashValue]

		if !ok {
			return false
		}
	}
	return true
}

// containsWithHash checks whether items for all the given hash values are present in the set.
func (set *Generic[T]) containsWithHash(hashValues ...uint64) bool {
	for _, hashValue := range hashValues {
		_, ok := set.lookup[hashValue]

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

	for hashValue, item := range set.lookup {
		out.directAdd(item.Value(), hashValue)
	}

	for hashValue, item := range other.lookup {
		out.directAdd(item.Value(), hashValue)
	}

	return out
}

// InplaceUnion calculates the union of `set` and `other` in-place, by modifying `set`.
func (set *Generic[T]) InplaceUnion(other *Generic[T]) {
	for hashValue, item := range other.lookup {
		set.directAdd(item.Value(), hashValue)
	}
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

	for hashValue, item := range set.lookup {
		if other.containsWithHash(hashValue) {
			out.directAdd(item.Value(), hashValue)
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

	for hashValue, item := range set.lookup {
		if !other.containsWithHash(hashValue) {
			out.directAdd(item.Value(), hashValue)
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
	for hashValue := range set.lookup {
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
	if len(set.lookup) != len(other.lookup) {
		return false
	}

	// At this point lengths are equal, so we can just compare one's items with the other's.
	for hashValue := range set.lookup {
		if !other.containsWithHash(hashValue) {
			return false
		}
	}

	return true
}

// IsEmpty returns true if the set is empty.
func (set *Generic[T]) IsEmpty() bool {
	return len(set.lookup) == 0
}

// Powerset generates the powerset of `set`.
//
// The powerset of a set `A` is the set of all subsets of `A`.
func (set *Generic[T]) Powerset() *[]Generic[T] {
	// The returned value is a slice of sets, rather than the set of sets one might expect.
	// Reason is that one otherwise runs into an 'instantiation cycle' due to generics.
	// *Set[*Set[int]] is a legitmate type, but *Set[*Set[T]] is not.

	powersetLength := int(math.Pow(2, float64(len(set.lookup))))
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
	powersetLength := uint(math.Pow(2, float64(len(set.lookup))))

	keys := make([]T, 0, len(set.lookup))
	for _, key := range set.lookup {
		keys = append(keys, key.Value())
	}

	for subsetIdx := uint(0); subsetIdx < powersetLength; subsetIdx++ {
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

// PowersetSubsetOfSizeIterator generates the subset of the powerset of `set`
// such that each element has the requested cardinality.
//
// See [PowersetIterator] for more details.
func (set *Generic[T]) PowersetSubsetOfSizeIterator(process func(subset *Generic[T]) bool, sizeFilter int) {
	items := set.ItemSlice()

	if len(items) > 64 || sizeFilter > 64 {
		panic("Generic.PowersetSubsetOfSizeIterator not yet implemented for generic sets with more than 64 items")
	}

	upto := big.Int{}
	upto.SetUint64(uint64(math.Pow(2, float64(len(items)))))

	//for selectorIterator.Next() && (selectorIterator.Value().Cmp(&upto) == -1) {

	selectorIterator := NewPermutationIterator(sizeFilter)
	//// While there's a next element, and it is < upto
	for selectorIterator.Next() && (selectorIterator.Value().Cmp(&upto) == -1) {
		subset := NewGenericWithCapacity(set.hasher, sizeFilter)
		selector := selectorIterator.Value()

		for itemIdx, item := range items {
			if selector.Bit(itemIdx) == 1 {
				subset.Add(item)
			}
		}

		cont := process(subset)
		if !cont {
			return
		}
	}
}

// WalkPowersetTree foo
func (set *Generic[T]) WalkPowersetTree(process func(subset *Generic[T], depth uint) bool) {
	// Rather than implementing the tree walk by recursion, which would be more elegant,
	// we use a custom stack.
	//
	// On the one hand this prevents having to pay the cost of recursion if the
	// size of the universe becomes large. More importantly it vastly simplifies
	// analysis of the code with e.g. profiling utilities, as the stack depth is
	// much smaller.
	type stackFrame struct {
		depth        uint
		currentSet   Generic[T]
		viaRightEdge bool
	}

	stack := stack.New[stackFrame](64)
	stack.Push(stackFrame{
		depth:        0,
		currentSet:   *NewGeneric[T](set.hasher),
		viaRightEdge: false,
	})

	setItems := set.ItemSlice()
	n := uint(len(setItems)) // Depth of the tree we traverse

	for stack.Size() > 0 {
		args := stack.Pop()

		// We skip calling `process` if we got here via a right edge,
		// as in this case it was already called with the same set before.
		if !args.viaRightEdge {
			// Don't walk subtree if `process` returns false
			if !process(&args.currentSet, args.depth) {
				continue
			}
		}

		if args.depth == n {
			// Reached a leaf node, nothing left to walk
			continue
		}

		// Walk right subtree
		stack.Push(stackFrame{
			depth:        args.depth + 1,
			currentSet:   args.currentSet,
			viaRightEdge: true,
		})

		// Walk left subtree
		setLeft := *args.currentSet.Clone()
		setLeft.Add(setItems[args.depth])
		stack.Push(stackFrame{
			depth:        args.depth + 1,
			currentSet:   setLeft,
			viaRightEdge: false,
		})

	}
}

func (set Generic[T]) String() string {
	values := make([]string, set.Size())
	idx := 0
	for item := range set.Items() {
		// If our item happens to implement Stringer we'll use its .String()
		// method. Otherwise we pass it to fmt.Sprintf to do its thing.
		if itemStringer, ok := any(item).(fmt.Stringer); ok {
			values[idx] = itemStringer.String()
		} else {
			values[idx] = fmt.Sprintf("%v", item)

		}

		idx++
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

// MarshalJSON serializes the set into a JSON string.
func (set Generic[T]) MarshalJSON() ([]byte, error) {
	return json.Marshal(set.items.Items())
}

// isIthBitSet returns true if the `i`-th bit of `x` is set.
//
// Counting starts at 0, and on the side of the least-significant bit.
func isIthBitSet(x uint, i int) bool {
	mask := uint(1 << i)
	return (x & mask) != 0
}

// isIthBitSetUint64 returns true if the `i`-th bit of `x` is set.
//
// Counting starts at 0, and on the side of the least-significant bit.
func isIthBitSetUint64(x uint64, i int) bool {
	mask := uint64(1 << i)
	return (x & mask) != 0
}
