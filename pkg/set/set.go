package set

import "fmt"

// Set defines the basic interface implemented by various set types.
type Set[T any] interface {
	Items() []T
	Size() int
	Add(items ...T)
	Remove(items ...T)
	Contains(items ...T)
	IsEmpty() bool
	Powerset() []Set[T]
	PowersetIterator(func(*Set[T]) bool)
	PowersetSubsetOfSizeIterator(func(*Generic[T]) bool, *int)
	// Likely have to exclude these as we use specialized operations
	Union(other *Set[T]) *Set[T]
	Intersection(other *Set[T]) *Set[T]
	Difference(other *Set[T]) *Set[T]
	SymmetricDifference(other *Set[T]) *Set[T]
	IsSubsetOf(other *Set[T]) bool
	IsEqual(other *Set[T]) bool

	fmt.Stringer
}
