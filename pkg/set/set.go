// Package set provides an implementation of mathematical sets.
package set

// Singleton instance of an empty struct.
var exists = struct{}{}

// Set is an implementation of a mathematical set atop a hash map.
//
// A set ensures uniqueness of its contents, and does not provide any ordering guarantees.
type Set[T comparable] struct {
	items map[T]struct{}
}

// New initializes a new set.
//
// If any items are passed as arguments, they are added to the constructed set.
func New[T comparable](items ...T) *Set[T] {
	set := Set[T]{
		items: make(map[T]struct{}),
	}

	for _, item := range items {
		set.Add(item)
	}

	return &set
}

// Add adds an element to the set.
func (set *Set[T]) Add(item T) {
	set.items[item] = exists
}

// Remove removes an element from the set.
func (set *Set[T]) Remove(item T) {
	delete(set.items, item)
}

// Contains checks whether an element is present in the set.
func (set *Set[T]) Contains(item T) bool {
	_, ok := set.items[item]
	return ok
}

// Union returns a new set which is the union of `set` and `other`.
//
// An element is in the union of two sets if it is present in at least one of the two sets.
func (set *Set[T]) Union(other *Set[T]) *Set[T] {
	out := New[T]()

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
func (set *Set[T]) Intersection(other *Set[T]) *Set[T] {
	out := New[T]()

	for item := range set.items {
		if _, ok := other.items[item]; ok {
			out.Add(item)
		}
	}

	return out
}

// Difference returns a new set which is the difference of `set` and `other`.
//
// An element is in the difference of sets `A` and `B` if it is present in `A`, but not in `B`.
func (set *Set[T]) Difference(other *Set[T]) *Set[T] {
	out := New[T]()

	for item := range set.items {
		if _, ok := other.items[item]; !ok {
			out.Add(item)
		}
	}

	return out
}

// IsEmpty returns true if the set is empty.
func (set *Set[T]) IsEmpty() bool {
	return len(set.items) == 0
}
