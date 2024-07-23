// Package doublylinkedlist provides a doubly-linked list.
package doublylinkedlist

// DoublyLinkedList is a doubly-linked list.
//
// It allows efficient adding and removing of elements, as well as iteration over
// its elements in a guaranteed order.
type DoublyLinkedList[T any] struct {
	first *item[T]
	last  *item[T]
	size  int
}

type item[T any] struct {
	next     *item[T]
	previous *item[T]
	value    T
	isGuard  bool
}

// New instantiates a new doubly linked list and adds items to it, if any.
func New[T any](items ...T) DoublyLinkedList[T] {
	headGuard := item[T]{isGuard: true}
	tailGuard := item[T]{isGuard: true}
	headGuard.next = &tailGuard
	tailGuard.previous = &headGuard

	list := DoublyLinkedList[T]{
		first: &headGuard,
		last:  &tailGuard,
	}

	list.Append(items...)

	return list
}

// Append adds items to the list.
//
// Items are added in the order in which they are passed to the method.
//
// The returned iterator will point to the last item which was added, i.e.
// the last item of the `values` slice if it is non-empty.
func (list *DoublyLinkedList[T]) Append(values ...T) Iterator[T] {
	for _, value := range values {
		newItem := item[T]{
			value: value,
		}

		// Establish predecessor <-> newItem
		predecessor := list.last.previous
		newItem.previous = predecessor
		predecessor.next = &newItem

		// Establish newItem <-> tail guard
		newItem.next = list.last
		list.last.previous = &newItem
	}

	list.size += len(values)

	return Iterator[T]{
		list: list,
		item: list.last.previous,
	}
}

// Size returns the number of elements in the list.
func (list *DoublyLinkedList[T]) Size() int {
	return list.size
}

// Items returns a slice of all items stored in the list.
func (list *DoublyLinkedList[T]) Items() []T {
	out := make([]T, 0, list.Size())

	// Start with first (potential) item of list
	item := list.first.next
	// And iterate until we get to tail guard
	for ; !item.isGuard; item = item.next {
		out = append(out, item.value)
	}

	return out
}

// Iterator returns a stateful iterator which can be used to iterate over items.
//
// By default it points in front of the first item. Call .Next() once to
// get to the first item.
func (list *DoublyLinkedList[T]) Iterator() Iterator[T] {
	it := Iterator[T]{
		item: list.first,
		list: list,
	}

	return it
}

// Iterator is a stateful iterator over a doubly linked list.
type Iterator[T any] struct {
	list *DoublyLinkedList[T]
	item *item[T]
}

// Next advances the iterator to the next item. Returns true
// if an item is present at the new position.
//
// Will panic if the iterator has already moved past the end of the list.
func (it *Iterator[T]) Next() bool {
	if it.item == it.list.last {
		panic("Iterator has moved past end of list")
	}

	it.item = it.item.next

	return !it.item.isGuard
}

// Remove removes the item the iterator currently points to from the list.
//
// After removal the iterator will point to the item to the left of
// the one which was just removed. This permits safe removal in a
// `for it.Next() { ... }` loop.
//
// Will panic if the iterator is not pointing at an element of the list.
func (it *Iterator[T]) Remove() {
	if it.item.isGuard {
		panic("Iterator has moved past end of list")
	}

	predecessor := it.item.previous
	successor := it.item.next
	predecessor.next = successor
	successor.previous = predecessor

	// Move iterator to previous element
	it.item = predecessor
	it.list.size--
}

// Value returns the item the iterator is pointing to.
//
// Will panic if the iterator is not pointing at an element of the list.
func (it *Iterator[T]) Value() T {
	if it.item.isGuard {
		panic("Iterator does not point to valid list item")
	}

	return it.item.value
}
