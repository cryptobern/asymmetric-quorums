package set

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestNewBitmap(t *testing.T) {
	// Empty initialization
	{
		set := NewBitmap()
		assert.Len(t, set.bitmaps, 1)
	}

	// Initialization with elements
	{
		set := NewBitmap(1, 2, 64, 65, 128)
		assert.Len(t, set.bitmaps, 3)
		assert.ElementsMatch(t, set.Items(), []uint64{1, 2, 64, 65, 128})
	}
}

func TestNewBitmapWithCapacity(t *testing.T) {
	// Capacity to store zero should still require a single uint64 to be allocated.
	{
		set := NewBitmapWithCapacity(0)
		assert.Len(t, set.bitmaps, 1)
	}

	// No items but a non-zero capacity
	{
		set := NewBitmapWithCapacity(256)
		assert.Len(t, set.bitmaps, 5)
	}

	// With items
	{
		set := NewBitmapWithCapacity(255, 1, 2, 3)
		assert.Len(t, set.bitmaps, 4)
		assert.ElementsMatch(t, set.Items(), []uint64{1, 2, 3})
	}
}

func TestBitmapSize(t *testing.T) {
	set := NewBitmap()
	assert.Equal(t, 0, set.Size())

	set.Add(1, 2, 3, 4)
	assert.Equal(t, 4, set.Size())

	set.Remove(2, 3)
	assert.Equal(t, 2, set.Size())
}

func TestBitmapAdd(t *testing.T) {
	set := NewBitmap()

	set.Add(1)
	assert.ElementsMatch(t, set.Items(), []uint64{1})

	// Chosen to be at end of first uint64
	set.Add(63)
	assert.ElementsMatch(t, set.Items(), []uint64{1, 63})
	assert.Len(t, set.bitmaps, 1)

	// And at start of next uint64
	set.Add(64)
	assert.ElementsMatch(t, set.Items(), []uint64{1, 63, 64})
	assert.Len(t, set.bitmaps, 2)

	// Adding existing element
	set.Add(1)
	assert.ElementsMatch(t, set.Items(), []uint64{1, 63, 64})

	set.Add(2, 3, 1024)
	assert.ElementsMatch(t, set.Items(), []uint64{1, 2, 3, 63, 64, 1024})
}

func TestBitmapRemove(t *testing.T) {
	set := NewBitmap(1, 2, 63, 64, 1024)

	// Removing existing element
	set.Remove(2)
	assert.ElementsMatch(t, set.Items(), []uint64{1, 63, 64, 1024})

	// Removing nonexisting element
	set.Remove(5)
	assert.ElementsMatch(t, set.Items(), []uint64{1, 63, 64, 1024})

	// Removing mixture of existing and nonexisting elements
	set.Remove(64, 65, 1024)
	assert.ElementsMatch(t, set.Items(), []uint64{1, 63})

	// Removing element past the end of the bitmap's allocated area
	set.Remove(10000)
	assert.ElementsMatch(t, set.Items(), []uint64{1, 63})
}

func TestBitmapGrow(t *testing.T) {
	set := NewBitmap()
	assert.Len(t, set.bitmaps, 1)

	set.grow(3*64 - 1)
	assert.Len(t, set.bitmaps, 3)
	set.grow(3 * 64)
	assert.Len(t, set.bitmaps, 4)

	set.grow(30*64 - 1)
	assert.Len(t, set.bitmaps, 30)
	set.grow(30 * 64)
	assert.Len(t, set.bitmaps, 31)

	// 'Grow' to smaller size than current one
	set.grow(5)
	assert.Len(t, set.bitmaps, 31)
}

func TestBitmapCapacity(t *testing.T) {
	// Allocate a single uint64 by default.
	{
		set := NewBitmap()
		assert.Equal(t, uint64(63), set.Capacity())
	}

	// Explicit allocation of 1 uint64
	{
		set := NewBitmapWithCapacity(20)
		assert.Equal(t, uint64(63), set.Capacity())
	}

	// Explicit allocation of larger capacity
	{
		set := NewBitmapWithCapacity(125)
		assert.Equal(t, uint64(127), set.Capacity())

		set.Add(128)
		assert.Equal(t, uint64(191), set.Capacity())
	}
}
