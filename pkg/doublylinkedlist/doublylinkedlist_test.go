package doublylinkedlist

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestNewDoublyLinkedList(t *testing.T) {
	// Empty list
	{
		list := New[int]()

		// Head guard
		assert.Nil(t, list.first.previous)
		assert.Equal(t, list.last, list.first.next)

		// Tail guard
		assert.Equal(t, list.first, list.last.previous)
		assert.Nil(t, list.last.next)

		assert.Len(t, list.Items(), 0)

		assert.Equal(t, 0, list.Size())
	}

	// List with single item
	{
		list := New(1)

		item := list.first.next

		assert.Equal(t, list.first, item.previous)
		assert.Equal(t, 1, item.value)
		assert.Equal(t, list.last, item.next)

		assert.Equal(t, 1, list.Size())
	}

	// List with items
	{
		values := []int{1, 2, 4, 8, 16}
		list := New(values...)

		// Starting with head guard
		item := list.first
		for idx := range values {
			item = item.next
			assert.Equal(t, values[idx], item.value)

			// First item is preceeded by head g uard
			if idx == 0 {
				assert.Equal(t, list.first, item.previous)
			} else {
				assert.Equal(t, values[idx-1], item.previous.value)
			}

			// Last item is preceeded by tail guard
			if idx == len(values)-1 {
				assert.Equal(t, list.last, item.next)
			} else {
				assert.Equal(t, values[idx+1], item.next.value)
			}
		}

		assert.Equal(t, 5, list.Size())
	}
}

func TestDoublyLinkedListAppend(t *testing.T) {
	list := New[int]()

	// Call with no arguments
	it := list.Append()
	assert.ElementsMatch(t, []int{}, list.Items())
	assert.Equal(t, list.first, it.item)

	it = list.Append(1)
	assert.ElementsMatch(t, []int{1}, list.Items())
	assert.Equal(t, 1, it.Value())

	// Another call with no arguments, for good measure.
	it = list.Append()
	assert.ElementsMatch(t, []int{1}, list.Items())
	assert.Equal(t, 1, it.Value())

	it = list.Append(2, 4)
	assert.ElementsMatch(t, []int{1, 2, 4}, list.Items())
	assert.Equal(t, 4, it.Value())

	it = list.Append(4, 8, 16)
	assert.ElementsMatch(t, []int{1, 2, 4, 4, 8, 16}, list.Items())
	assert.Equal(t, 16, it.Value())
}

func TestDoublyLinkedListIterator(t *testing.T) {
	{
		list := New[int]()

		it := list.Iterator()
		assert.Equal(t, list.first, it.item)
		assert.False(t, it.Next())
		assert.Equal(t, &list, it.list)
	}

	{
		list := New(1, 2, 4, 8, 16)

		it := list.Iterator()
		assert.Equal(t, list.first, it.item)
		assert.True(t, it.Next())
		assert.Equal(t, &list, it.list)
	}
}

func TestDoublyLinkedListSize(t *testing.T) {
	list := New[int]()
	assert.Equal(t, 0, list.Size())

	list.Append(1, 2, 4)
	assert.Equal(t, 3, list.Size())

	list.Append(4, 8)
	assert.Equal(t, 5, list.Size())

	// Remove two elements
	it := list.Iterator()
	it.Next()
	it.Remove()
	it.Next()
	it.Remove()
	assert.Equal(t, 3, list.Size())
}

func TestIteratorIteration(t *testing.T) {
	values := []int{1, 2, 4, 8, 16}
	list := New(values...)

	it := list.Iterator()
	for idx := 0; idx < len(values); idx++ {
		if idx < len(values) {
			assert.True(t, it.Next())
		} else {
			assert.False(t, it.Next())
		}

		assert.Equal(t, values[idx], it.Value())
	}

	// After iteration it should be one short of the tail guard
	assert.Equal(t, list.last, it.item.next)
}

func TestIteratorNext(t *testing.T) {
	// Panics if already at end
	list := New(1, 2, 4)
	it := list.Iterator()

	assert.True(t, it.Next()) // Now points to `1`
	assert.True(t, it.Next()) // Now points to `2`
	assert.True(t, it.Next()) // Now points to `4`

	// Now points to tail guard
	assert.False(t, it.Next())
	assert.Equal(t, list.last, it.item)
}

func TestIteratorNextPanicsIfPastEnd(t *testing.T) {
	list := New(1, 2, 4)
	it := list.Iterator()

	it.Next()
	it.Next()
	it.Next()
	it.Next()
	// Now at tail guard

	assert.Panics(t, func() { it.Next() })
}

func TestIteratorValuePanics(t *testing.T) {
	list := New(1, 2, 4)

	// Panics if on head guard
	{
		it := list.Iterator()
		assert.Panics(t, func() { it.Value() })
	}

	// Panics if on tail guard
	{
		it := list.Iterator()
		it.Next()
		it.Next()
		it.Next()
		it.Next()
		// Now at tail guard

		assert.Panics(t, func() { it.Value() })
	}
}

func TestIteratorRemove(t *testing.T) {
	// Removing first element
	{
		list := New(1, 2, 4, 8, 16)
		it := list.Iterator()
		it.Next()

		it.Remove()
		assert.Equal(t, []int{2, 4, 8, 16}, list.Items())
		// Should now point to head guard
		assert.Equal(t, list.first, it.item)
	}

	// Removing in middle
	{
		list := New(1, 2, 4, 8, 16)
		it := list.Iterator()
		it.Next()
		it.Next()

		// Now points to `2`
		it.Remove()
		assert.Equal(t, []int{1, 4, 8, 16}, list.Items())
		// Should now point to preceeding element, the `1`
		assert.Equal(t, 1, it.Value())
	}

	// Removing last element
	{
		list := New(1, 2, 4, 8, 16)
		it := list.Iterator()
		it.Next()
		it.Next()
		it.Next()
		it.Next()
		it.Next()

		it.Remove()
		assert.Equal(t, []int{1, 2, 4, 8}, list.Items())
		// Should now point to preceeding element, the `8`
		assert.Equal(t, 8, it.Value())
	}
}

func TestIteratorRemovePanics(t *testing.T) {
	list := New(1, 2, 4)

	// Panics if on head guard
	{
		it := list.Iterator()
		assert.Panics(t, func() { it.Remove() })
	}

	// Panics if on tail guard
	{
		it := list.Iterator()
		it.Next()
		it.Next()
		it.Next()
		it.Next()
		assert.Panics(t, func() { it.Remove() })
	}
}
