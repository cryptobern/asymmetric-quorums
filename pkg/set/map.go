package set

var exists = struct{}{}

// Map is an implementation of a mathematical set atop a hash map.
//
// Unlike [Generic] it only supports items which fulfill the [comparable] type
// constraint, but it does not require the user to provide a way to hash items.
type Map[T comparable] struct {
	items map[T]struct{}
}

// NewMap initializes a new map set.
func NewMap[T comparable](items ...T) *Map[T] {
	return NewMapWithCapacity(len(items), items...)
}

// NewMapWithCapacity initializes a new map set with a capacity hint.
func NewMapWithCapacity[T comparable](capacity int, items ...T) *Map[T] {
	set := Map[T]{
		items: make(map[T]struct{}, capacity),
	}

	set.Add(items...)

	return &set
}

// Size returns the size of the set.
func (set *Map[T]) Size() int {
	return len(set.items)
}

// Add adds elements to the set.
func (set *Map[T]) Add(items ...T) {
	for _, item := range items {
		set.items[item] = exists
	}
}

// Contains checks whether all elements are present in the set.
func (set *Map[T]) Contains(items ...T) bool {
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
func (set *Map[T]) Union(other *Map[T]) *Map[T] {
	// As an initial guess for the capacity we'll use the larger of the two.
	// This is a lower bound.
	capacity := set.Size()
	if other.Size() > capacity {
		capacity = other.Size()
	}

	out := NewMapWithCapacity[T](capacity)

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
func (set *Map[T]) Intersection(other *Map[T]) *Map[T] {
	// As an initial guess for the capacity we'll use the smaller of the two.
	// This is an approximation, the accuracy of which will depend on how much
	// the two sets overlap.
	capacity := set.Size()
	if other.Size() < capacity {
		capacity = other.Size()
	}

	out := NewMapWithCapacity[T](capacity)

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
func (set *Map[T]) Difference(other *Map[T]) *Map[T] {
	// As an initial guess for the capacity we'll use the larger of the two.
	// This is an upper bound at the chance of wasting some memory.
	capacity := set.Size()
	if other.Size() > capacity {
		capacity = other.Size()
	}

	out := NewMapWithCapacity[T](capacity)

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
func (set *Map[T]) IsSubsetOf(other *Map[T]) bool {
	for item := range set.items {
		if !other.Contains(item) {
			return false
		}
	}

	return true
}
