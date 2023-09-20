package set

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestNew(t *testing.T) {
	set := New[int](1, 2, 3)

	expected := map[int]struct{}{
		1: {},
		2: {},
		3: {},
	}
	assert.Equal(t, expected, set.items)
}

func TestAdd(t *testing.T) {
	set := New[int]()
	set.Add(1)
	set.Add(2)
	set.Add(1)
	set.Add(3)

	expected := map[int]struct{}{
		1: {},
		2: {},
		3: {},
	}
	assert.Equal(t, expected, set.items)
}

func TestDelete(t *testing.T) {
	set := New[int](1, 2)
	set.Remove(1)

	expected := map[int]struct{}{
		2: {},
	}
	assert.Equal(t, expected, set.items)

	// Removing non-existant item should be fine.
	set.Remove(3)

	set.Remove(2)
	assert.Equal(t, map[int]struct{}{}, set.items)
}

func TestContains(t *testing.T) {
	set := New[int](1, 2)

	assert.True(t, set.Contains(1), "Set should contain item 1")
	assert.True(t, set.Contains(2), "Set should contain item 2")
	assert.False(t, set.Contains(3), "Set should not contain item 3")
}

func TestUnion(t *testing.T) {
	a := New[int](1, 2, 3)
	b := New[int](2, 3, 4)

	expected := map[int]struct{}{
		1: {},
		2: {},
		3: {},
		4: {},
	}
	assert.Equal(t, expected, a.Union(b).items)
	// Union should be commutative
	assert.Equal(t, expected, b.Union(a).items)
}

func TestIntersection(t *testing.T) {
	a := New[int](1, 2, 3)
	b := New[int](2, 3, 4)

	expected := map[int]struct{}{
		2: {},
		3: {},
	}
	assert.Equal(t, expected, a.Intersection(b).items)
	// Intersection should be commutative
	assert.Equal(t, expected, b.Intersection(a).items)
}

func TestDifference(t *testing.T) {
	a := New[int](1, 2, 3)
	b := New[int](2, 3, 4)

	expected := map[int]struct{}{
		1: {},
	}
	assert.Equal(t, expected, a.Difference(b).items)

	expected = map[int]struct{}{
		4: {},
	}
	assert.Equal(t, expected, b.Difference(a).items)

	expected = map[int]struct{}{}
	assert.Equal(t, expected, a.Difference(a).items)
}

func TestIsEmpty(t *testing.T) {
	set := New[int]()
	assert.True(t, set.IsEmpty(), "Set should be empty")

	set.Add(1)
	assert.False(t, set.IsEmpty(), "Set should not be empty")

	set.Remove(1)
	assert.True(t, set.IsEmpty(), "Set should be empty")
}
