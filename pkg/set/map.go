package set

var exists = struct{}{}

// MapSet is a direct implementation of a mathematical set atop a hash map.
type MapSet[T comparable] struct {
	items map[T]struct{}
}

// NewMapSet initializes a new map set.
func NewMapSet[T comparable](items ...T) *MapSet[T] {
	return NewMapSetWithCapacity(len(items), items...)
}

// NewMapSetWithCapacity initializes a new map set with a capacity hint.
func NewMapSetWithCapacity[T comparable](capacity int, items ...T) *MapSet[T] {
	set := MapSet[T]{
		items: make(map[T]struct{}, capacity),
	}

	set.Add(items...)

	return &set
}

// Size returns the size of the set.
func (set *MapSet[T]) Size() int {
	return len(set.items)
}

// Add adds elements to the set.
func (set *MapSet[T]) Add(items ...T) {
	for _, item := range items {
		set.items[item] = exists
	}
}

// Contains checks whether all elements are present in the set.
func (set *MapSet[T]) Contains(items ...T) bool {
	for _, item := range items {
		_, ok := set.items[item]

		if !ok {
			return false
		}
	}
	return true
}

// Union returns a new set which is the union of `set` and `other`.
//
// An element is in the union of two sets if it is present in at least one of the two sets.
func (set *MapSet[T]) Union(other *MapSet[T]) *MapSet[T] {
	// As an initial guess for the capacity we'll use the larger of the two.
	// This is a lower bound.
	capacity := set.Size()
	if other.Size() > capacity {
		capacity = other.Size()
	}

	out := NewMapSetWithCapacity[T](capacity)

	for item := range set.items {
		out.Add(item)
	}

	for item := range other.items {
		out.Add(item)
	}

	return out
}

// Intersection returns a new set which is the intersection of `set` and `other`.
//
// An element is in the intersetion of two sets if it is present in both of the two sets.
func (set *MapSet[T]) Intersection(other *MapSet[T]) *MapSet[T] {
	// As an initial guess for the capacity we'll use the smaller of the two.
	// This is an approximation, the accuracy of which will depend on how much
	// the two sets overlap.
	capacity := set.Size()
	if other.Size() < capacity {
		capacity = other.Size()
	}

	out := NewMapSetWithCapacity[T](capacity)

	for item := range set.items {
		if other.Contains(item) {
			out.Add(item)
		}
	}

	return out
}

// Difference returns a new set which is the difference of `set` and `other`.
//
// An element is in the difference of sets `A` and `B` if it is present in `A`, but not in `B`.
func (set *MapSet[T]) Difference(other *MapSet[T]) *MapSet[T] {
	// As an initial guess for the capacity we'll use the larger of the two.
	// This is an upper bound at the chance of wasting some memory.
	capacity := set.Size()
	if other.Size() > capacity {
		capacity = other.Size()
	}

	out := NewMapSetWithCapacity[T](capacity)

	for item := range set.items {
		if !other.Contains(item) {
			out.Add(item)
		}
	}

	return out
}

// IsSubsetOf returns whether `set` is a subset of `other`.
//
// Set `A` is a subset of set `B` if all elements of `A` are contained in `B`.
func (set *MapSet[T]) IsSubsetOf(other *MapSet[T]) bool {
	for item := range set.items {
		if !other.Contains(item) {
			return false
		}
	}

	return true
}
