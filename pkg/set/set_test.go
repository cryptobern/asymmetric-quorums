package set

import (
	"fmt"
	"strings"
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

func TestSize(t *testing.T) {
	set := New[int]()
	assert.Equal(t, 0, set.Size())

	set.Add(1, 2, 3, 4, 5)
	assert.Equal(t, 5, set.Size())

	set.Remove(1, 2)
	assert.Equal(t, 3, set.Size())
}

func TestItems(t *testing.T) {
	set := New[int](1, 2, 3, 4, 5, 6)
	assert.ElementsMatch(t, []int{1, 2, 3, 4, 5, 6}, set.Items())
}

func TestAdd(t *testing.T) {
	set := New[int]()

	set.Add(1)
	expected := map[int]struct{}{
		1: {},
	}
	assert.Equal(t, expected, set.items)

	set.Add(2, 3)
	expected = map[int]struct{}{
		1: {},
		2: {},
		3: {},
	}
	assert.Equal(t, expected, set.items)
}

func TestDelete(t *testing.T) {
	set := New[int](1, 2, 3, 4)

	set.Remove(1)
	expected := map[int]struct{}{
		2: {},
		3: {},
		4: {},
	}
	assert.Equal(t, expected, set.items)

	set.Remove(2, 3)
	expected = map[int]struct{}{
		4: {},
	}
	assert.Equal(t, expected, set.items)

	// Removing non-existant item should be fine.
	set.Remove(4, 5, 6)
	assert.Equal(t, map[int]struct{}{}, set.items)
}

func TestContains(t *testing.T) {
	set := New[int](1, 2)

	assert.True(t, set.Contains(1), "Set should contain item 1")
	assert.True(t, set.Contains(2), "Set should contain item 2")
	assert.True(t, set.Contains(1, 2), "Set should contain all of items 1 and 2")

	assert.False(t, set.Contains(3), "Set should not contain item 3")
	assert.False(t, set.Contains(1, 2, 3), "Set should not contain all of items 1, 2 and 3")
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

func TestIsSubset(t *testing.T) {
	a := New[int](1, 2, 3, 4, 5, 6)

	// Proper subset
	b := New[int](2, 5, 6)
	assert.True(t, b.IsSubsetOf(a), "B should be subset of A")

	// Equality
	assert.True(t, a.IsSubsetOf(a), "A should be subset of itself")
	assert.True(t, b.IsSubsetOf(b), "A should be subset of itself")

	// Contains surplus elements
	c := New[int](2, 5, 6, 7)
	assert.False(t, c.IsSubsetOf(a), "C should not be subset of A")

	// No intersection at all
	d := New[int](0, 7, 8)
	assert.False(t, d.IsSubsetOf(a), "D should not be subset of A")
}

func TestIsEmpty(t *testing.T) {
	set := New[int]()
	assert.True(t, set.IsEmpty(), "Set should be empty")

	set.Add(1)
	assert.False(t, set.IsEmpty(), "Set should not be empty")

	set.Remove(1)
	assert.True(t, set.IsEmpty(), "Set should be empty")
}

func TestPowerset(t *testing.T) {
	set := New[int](1, 2, 3, 4)

	expected := []*Set[int]{
		New[int](),

		New[int](1),
		New[int](2),
		New[int](3),
		New[int](4),

		New[int](1, 2),
		New[int](1, 3),
		New[int](1, 4),

		New[int](2, 3),
		New[int](2, 4),

		New[int](3, 4),

		New[int](1, 2, 3),
		New[int](1, 2, 4),
		New[int](1, 3, 4),
		New[int](2, 3, 4),

		New[int](1, 2, 3, 4),
	}

	assert.ElementsMatch(t, expected, set.Powerset())
}

func TestPowersetIterator(t *testing.T) {
	set := New[int](1, 2, 3, 4)

	expected := []*Set[int]{
		New[int](),

		New[int](1),
		New[int](2),
		New[int](3),
		New[int](4),

		New[int](1, 2),
		New[int](1, 3),
		New[int](1, 4),

		New[int](2, 3),
		New[int](2, 4),

		New[int](3, 4),

		New[int](1, 2, 3),
		New[int](1, 2, 4),
		New[int](1, 3, 4),
		New[int](2, 3, 4),

		New[int](1, 2, 3, 4),
	}

	out := make([]*Set[int], 0)
	// Collect all values
	collector := func(subset *Set[int]) bool {
		out = append(out, subset)
		return true
	}
	set.PowersetIterator(collector)

	assert.Equal(t, 16, len(out))
	assert.ElementsMatch(t, expected, out)
}

func TestPowersetIteratorEarlyExit(t *testing.T) {
	set := New[int](1, 2, 3, 4)

	out := make([]*Set[int], 0, 6)
	boundedCollector := func(subset *Set[int]) bool {
		out = append(out, subset)
		return len(out) < 6
	}
	set.PowersetIterator(boundedCollector)

	assert.Equal(t, 6, len(out))
	// Can't test which elements it contains, as the order in which they are stored in
	// the set, and thus the order in which the subsets are generated, is not well-defined.
	// We would know that it'd correspond to the subsets with bitmask
	// 0000, 0001, 0010, 0011, 0100, 0101, but we don't know which elements these are.
}

func TestPowersetSubsetOfSizeIterator(t *testing.T) {
	set := New[int](1, 2, 3, 4)

	expected := []*Set[int]{
		New[int](1, 2, 3),
		New[int](1, 2, 4),
		New[int](1, 3, 4),
		New[int](2, 3, 4),
	}

	out := make([]*Set[int], 0)
	// Collect all values
	collector := func(subset *Set[int]) bool {
		out = append(out, subset)
		return true
	}
	sizeFilter := 3
	set.PowersetSubsetOfSizeIterator(collector, &sizeFilter)

	assert.Equal(t, 4, len(out))
	assert.ElementsMatch(t, expected, out)
}

func TestIsIthBitSet(t *testing.T) {
	assert.True(t, isIthBitSet(1, 0))
	assert.False(t, isIthBitSet(1, 2))

	assert.True(t, isIthBitSet(2, 1))
	assert.False(t, isIthBitSet(2, 7))

	assert.True(t, isIthBitSet(128, 7))
	assert.False(t, isIthBitSet(128, 5))

	assert.False(t, isIthBitSet(42, 0))
	assert.True(t, isIthBitSet(42, 1))
	assert.False(t, isIthBitSet(42, 2))
	assert.True(t, isIthBitSet(42, 3))
	assert.False(t, isIthBitSet(42, 4))
	assert.True(t, isIthBitSet(42, 5))
	assert.False(t, isIthBitSet(42, 6))
	assert.False(t, isIthBitSet(42, 7))

	assert.True(t, isIthBitSet(255, 0))
	assert.True(t, isIthBitSet(255, 1))
	assert.True(t, isIthBitSet(255, 7))
}

func TestIsEqual(t *testing.T) {
	a := New[int](1, 2, 3, 4, 5, 6, 7)
	b := New[int](1, 2, 3, 4, 5, 6, 7)
	assert.True(t, a.IsEqual(b), "A should be equal to B")
	assert.True(t, b.IsEqual(a), "B should be equal to A")

	// B \subset A
	b.Remove(5)
	assert.False(t, a.IsEqual(b), "A should not be equal to B")
	assert.False(t, b.IsEqual(a), "B should not be equal to A")

	// A \subset B
	a.Remove(1, 2, 5)
	assert.False(t, a.IsEqual(b), "A should not be equal to B")
	assert.False(t, b.IsEqual(a), "B should not be equal to A")

	// Equal length but not equal sets
	a = New[int](2, 3, 4, 5, 6, 7)
	b = New[int](1, 2, 3, 4, 5, 6)
	assert.False(t, a.IsEqual(b), "A should not be equal to B")
	assert.False(t, b.IsEqual(a), "B should not be equal to A")
}

func TestString(t *testing.T) {
	a := New[int](1, 2, 3, 4, 5, 6, 7)
	out := a.String()
	// We don't know the order in which items will be printed, so...
	assert.Regexp(t, "^\\{[0-9, ]+\\}$", out)
	for _, item := range a.Items() {
		// The item followed by either:
		// - "}" if it's the last in the printout
		// - ", " else
		pattern := fmt.Sprintf("%d(, |\\})", item)
		assert.Regexp(t, pattern, out)
	}
	assert.Equal(t, a.Size()-1, strings.Count(out, ","), "Expected %d commas in output, got %d", a.Size()-1, strings.Count(out, ","))

	b := New[int](42)
	assert.Equal(t, "{42}", b.String())
}
