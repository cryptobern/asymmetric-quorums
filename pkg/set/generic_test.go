package set

import (
	"fmt"
	"math/rand"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"gitlab.inf.unibe.ch/crypto/2023.asymmetric.consensus/asymmetric-quorums/pkg/doublylinkedlist"
)

func TestGenericNew(t *testing.T) {
	set := NewGeneric[int](IntHasher, 1, 2, 3)

	expectedItems := doublylinkedlist.New(1, 2, 3)
	assert.Equal(t, expectedItems, set.items)
}

func TestGenericSize(t *testing.T) {
	set := NewGeneric[int](IntHasher)
	assert.Equal(t, 0, set.Size())

	set.Add(1, 2, 3, 4, 5)
	assert.Equal(t, 5, set.Size())

	set.Remove(1, 2)
	assert.Equal(t, 3, set.Size())
}

func TestGenericItems(t *testing.T) {
	set := NewGeneric[int](IntHasher, 1, 2, 3, 4, 5, 6)
	out := make([]int, 0)

	for x := range set.Items() {
		out = append(out, x)
	}

	assert.ElementsMatch(t, []int{1, 2, 3, 4, 5, 6}, out)
}

func TestGenericItemSlice(t *testing.T) {
	set := NewGeneric[int](IntHasher, 1, 2, 3, 4, 5, 6)
	assert.ElementsMatch(t, []int{1, 2, 3, 4, 5, 6}, set.ItemSlice())
}

func TestGenericIterator(t *testing.T) {
	set := NewGeneric[int](IntHasher, 1, 2, 3, 4, 5, 6)
	it := set.Iterator()

	assert.True(t, it.Next())
	assert.Equal(t, 1, it.Value())

	assert.True(t, it.Next())
	assert.Equal(t, 2, it.Value())

	assert.True(t, it.Next())
	assert.Equal(t, 3, it.Value())

	assert.True(t, it.Next())
	assert.Equal(t, 4, it.Value())

	assert.True(t, it.Next())
	assert.Equal(t, 5, it.Value())

	assert.True(t, it.Next())
	assert.Equal(t, 6, it.Value())

	assert.False(t, it.Next())
}

func TestGenericAdd(t *testing.T) {
	set := NewGeneric[int](IntHasher)

	set.Add(1)
	assert.ElementsMatch(t, []int{1}, set.ItemSlice())

	set.Add(2, 3)
	assert.ElementsMatch(t, []int{1, 2, 3}, set.ItemSlice())
}

func TestGenericWipe(t *testing.T) {
	set := NewGeneric[int](IntHasher, 1, 2, 3, 4)
	assert.Equal(t, 4, set.items.Size())

	set.Wipe()
	assert.ElementsMatch(t, []int{}, set.ItemSlice())
	assert.Equal(t, 0, set.items.Size())
}

func TestGenericRemove(t *testing.T) {
	set := NewGeneric[int](IntHasher, 1, 2, 3, 4)
	assert.Equal(t, 4, set.items.Size())

	set.Remove(1)
	assert.ElementsMatch(t, []int{2, 3, 4}, set.ItemSlice())
	assert.Equal(t, 3, set.items.Size())

	set.Remove(2, 3)
	assert.ElementsMatch(t, []int{4}, set.ItemSlice())
	assert.Equal(t, 1, set.items.Size())

	// Removing non-existant item should be fine.
	set.Remove(4, 5, 6)
	assert.ElementsMatch(t, []int{}, set.ItemSlice())
	assert.Equal(t, 0, set.items.Size())
}

func TestGenericContains(t *testing.T) {
	set := NewGeneric[int](IntHasher, 1, 2)

	assert.True(t, set.Contains(1), "Set should contain item 1")
	assert.True(t, set.Contains(2), "Set should contain item 2")
	assert.True(t, set.Contains(1, 2), "Set should contain all of items 1 and 2")

	assert.False(t, set.Contains(3), "Set should not contain item 3")
	assert.False(t, set.Contains(1, 2, 3), "Set should not contain all of items 1, 2 and 3")
}

func TestGenericUnion(t *testing.T) {
	a := NewGeneric[int](IntHasher, 1, 2, 3)
	b := NewGeneric[int](IntHasher, 2, 3, 4)

	expected := []int{1, 2, 3, 4}
	assert.ElementsMatch(t, expected, a.Union(b).ItemSlice())
	// Union should be commutative
	assert.ElementsMatch(t, expected, b.Union(a).ItemSlice())
}

func TestGenericInplaceUnion(t *testing.T) {
	a := NewGeneric[int](IntHasher, 1, 2, 3)
	b := NewGeneric[int](IntHasher, 2, 3, 4)

	expected := []int{1, 2, 3, 4}
	a.InplaceUnion(b)
	assert.ElementsMatch(t, expected, a.ItemSlice())
}

func TestGenericIntersection(t *testing.T) {
	a := NewGeneric[int](IntHasher, 1, 2, 3)
	b := NewGeneric[int](IntHasher, 2, 3, 4)

	expected := []int{2, 3}

	assert.ElementsMatch(t, expected, a.Intersection(b).ItemSlice())
	// Intersection should be commutative
	assert.ElementsMatch(t, expected, b.Intersection(a).ItemSlice())
}

func TestGenericDifference(t *testing.T) {
	a := NewGeneric[int](IntHasher, 1, 2, 3)
	b := NewGeneric[int](IntHasher, 2, 3, 4)

	assert.ElementsMatch(t, []int{1}, a.Difference(b).ItemSlice())

	assert.ElementsMatch(t, []int{4}, b.Difference(a).ItemSlice())

	assert.ElementsMatch(t, []int{}, a.Difference(a).ItemSlice())
}

func TestGenericSymmetricDifference(t *testing.T) {
	a := NewGeneric[int](IntHasher, 1, 2, 3)
	b := NewGeneric[int](IntHasher, 2, 3, 4)

	assert.ElementsMatch(t, []int{1, 4}, a.SymmetricDifference(b).ItemSlice())
	assert.ElementsMatch(t, []int{1, 4}, b.SymmetricDifference(a).ItemSlice())

	assert.ElementsMatch(t, []int{}, a.SymmetricDifference(a).ItemSlice())

}

func TestGenericIsSubsetOf(t *testing.T) {
	a := NewGeneric[int](IntHasher, 1, 2, 3, 4, 5, 6)

	// Proper subset
	b := NewGeneric[int](IntHasher, 2, 5, 6)
	assert.True(t, b.IsSubsetOf(a), "B should be subset of A")

	// Equality
	assert.True(t, a.IsSubsetOf(a), "A should be subset of itself")
	assert.True(t, b.IsSubsetOf(b), "A should be subset of itself")

	// Contains surplus elements
	c := NewGeneric[int](IntHasher, 2, 5, 6, 7)
	assert.False(t, c.IsSubsetOf(a), "C should not be subset of A")

	// No intersection at all
	d := NewGeneric[int](IntHasher, 0, 7, 8)
	assert.False(t, d.IsSubsetOf(a), "D should not be subset of A")
}

func TestGenericIsEmpty(t *testing.T) {
	set := NewGeneric[int](IntHasher)
	assert.True(t, set.IsEmpty(), "Set should be empty")

	set.Add(1)
	assert.False(t, set.IsEmpty(), "Set should not be empty")

	set.Remove(1)
	assert.True(t, set.IsEmpty(), "Set should be empty")
}

// checkSlicesOfSetsAreEqual checks whether the two slices contain the same sets.
//
// It is similar to assert.ElementsMatch, except it uses `Set.IsEqual()` to check equality
// rather than the `==` operator.
// Sets cannot be compared via `==` as two instances (even if containing the same elements)
// will have a different hash seed, and thus never be equal.
func checkSlicesOfSetsAreEqual[T any](t *testing.T, expected []Generic[T], powerset []Generic[T]) {
	// The order in which subsets are generated by .Powerset() depends on
	// the order in which they elements are returned from the hashmap which is
	// non-deterministic.
	// As such we can't be sure that expected[idx] == set.Powerset()[idx].
	// Thus we just check if any of the `n` values match. This is inherently an
	// `O(n^2)` operation, but eh.
	assert.Len(t, powerset, len(expected))
	for _, expectedSet := range expected {
		foudMatchingSet := false
		for _, subset := range powerset {
			if expectedSet.IsEqual(&subset) {
				foudMatchingSet = true
				break
			}
		}

		assert.True(t, foudMatchingSet, "Expected to find set matching %s in powerset", expectedSet)
	}
}

func TestGenericPowerset(t *testing.T) {
	set := NewGeneric[int](IntHasher, 1, 2, 3, 4)

	// We use sets' items rather than sets themselves as the later
	// contain a random hash seed, so will not be equal in any case.
	expected := []Generic[int]{
		*NewGeneric[int](IntHasher),

		*NewGeneric[int](IntHasher, 1),
		*NewGeneric[int](IntHasher, 2),
		*NewGeneric[int](IntHasher, 3),
		*NewGeneric[int](IntHasher, 4),

		*NewGeneric[int](IntHasher, 1, 2),
		*NewGeneric[int](IntHasher, 1, 3),
		*NewGeneric[int](IntHasher, 1, 4),

		*NewGeneric[int](IntHasher, 2, 3),
		*NewGeneric[int](IntHasher, 2, 4),

		*NewGeneric[int](IntHasher, 3, 4),

		*NewGeneric[int](IntHasher, 1, 2, 3),
		*NewGeneric[int](IntHasher, 1, 2, 4),
		*NewGeneric[int](IntHasher, 1, 3, 4),

		*NewGeneric[int](IntHasher, 2, 3, 4),

		*NewGeneric[int](IntHasher, 1, 2, 3, 4),
	}

	checkSlicesOfSetsAreEqual(t, expected, *set.Powerset())
}

func TestGenericPowersetIterator(t *testing.T) {
	set := NewGeneric[int](IntHasher, 1, 2, 3, 4)

	expected := []Generic[int]{
		*NewGeneric[int](IntHasher),

		*NewGeneric[int](IntHasher, 1),
		*NewGeneric[int](IntHasher, 2),
		*NewGeneric[int](IntHasher, 3),
		*NewGeneric[int](IntHasher, 4),

		*NewGeneric[int](IntHasher, 1, 2),
		*NewGeneric[int](IntHasher, 1, 3),
		*NewGeneric[int](IntHasher, 1, 4),

		*NewGeneric[int](IntHasher, 2, 3),
		*NewGeneric[int](IntHasher, 2, 4),

		*NewGeneric[int](IntHasher, 3, 4),

		*NewGeneric[int](IntHasher, 1, 2, 3),
		*NewGeneric[int](IntHasher, 1, 2, 4),
		*NewGeneric[int](IntHasher, 1, 3, 4),
		*NewGeneric[int](IntHasher, 2, 3, 4),

		*NewGeneric[int](IntHasher, 1, 2, 3, 4),
	}

	out := make([]Generic[int], 0)
	// Collect all values
	collector := func(subset *Generic[int]) bool {
		out = append(out, *subset)
		return true
	}
	set.PowersetIterator(collector)

	checkSlicesOfSetsAreEqual(t, expected, out)
}

func TestGenericPowersetIteratorEarlyExit(t *testing.T) {
	set := NewGeneric[int](IntHasher, 1, 2, 3, 4)

	out := make([]*Generic[int], 0, 6)
	boundedCollector := func(subset *Generic[int]) bool {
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

func TestGenericPowersetSubsetOfSizeIterator(t *testing.T) {
	set := NewGeneric[int](IntHasher, 1, 2, 3, 4)

	expected := []Generic[int]{
		*NewGeneric[int](IntHasher, 1, 2, 3),
		*NewGeneric[int](IntHasher, 1, 2, 4),
		*NewGeneric[int](IntHasher, 1, 3, 4),
		*NewGeneric[int](IntHasher, 2, 3, 4),
	}

	out := make([]Generic[int], 0)
	// Collect all values
	collector := func(subset *Generic[int]) bool {
		out = append(out, *subset)
		return true
	}
	sizeFilter := 3
	set.PowersetSubsetOfSizeIterator(collector, sizeFilter)

	checkSlicesOfSetsAreEqual(t, expected, out)
}

func TestGenericIsIthBitSet(t *testing.T) {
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

func TestGenericIsEqual(t *testing.T) {
	a := NewGeneric[int](IntHasher, 1, 2, 3, 4, 5, 6, 7)
	b := NewGeneric[int](IntHasher, 1, 2, 3, 4, 5, 6, 7)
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
	a = NewGeneric[int](IntHasher, 2, 3, 4, 5, 6, 7)
	b = NewGeneric[int](IntHasher, 1, 2, 3, 4, 5, 6)
	assert.False(t, a.IsEqual(b), "A should not be equal to B")
	assert.False(t, b.IsEqual(a), "B should not be equal to A")
}

func TestGenericString(t *testing.T) {
	a := NewGeneric[int](IntHasher, 1, 2, 3, 4, 5, 6, 7)
	out := a.String()
	// We don't know the order in which items will be printed, so...
	assert.Regexp(t, "^\\{[0-9, ]+\\}$", out)
	for item := range a.Items() {
		// The item followed by either:
		// - "}" if it's the last in the printout
		// - ", " else
		pattern := fmt.Sprintf("%d(, |\\})", item)
		assert.Regexp(t, pattern, out)
	}
	assert.Equal(t, a.Size()-1, strings.Count(out, ","), "Expected %d commas in output, got %d", a.Size()-1, strings.Count(out, ","))

	b := NewGeneric[int](IntHasher, 42)
	assert.Equal(t, "{42}", b.String())
}

func TestGenericStringNested(t *testing.T) {
	// Only one item each so order is guaranteed.
	set := NewGeneric[Generic[int]](GenericHasher[int],
		*NewGeneric[int](IntHasher, 1),
	)
	expected := "{{1}}"
	assert.Equal(t, expected, set.String())

	// No guarantees here, sir.
	set = NewGeneric[Generic[int]](GenericHasher[int],
		*NewGeneric[int](IntHasher, 1, 2, 3),
		*NewGeneric[int](IntHasher, 4, 5, 6),
		*NewGeneric[int](IntHasher, 7, 8),
	)
	out := set.String()
	commaCount := 2 + 2 + 2 + 1
	assert.Regexp(t, "^\\{\\{[0-9, ]+\\}, \\{[0-9, ]+\\}, \\{[0-9, ]+\\}\\}$", out)
	for i := 0; i < set.Size(); i++ {
		// The item followed by either:
		// - "}" if it's the last in the printout
		// - ", " else
		// We can't assert anything about the way the item is formatted
		// though, as that is also non-deterministic.
		pattern := "\\{[0-9, ]+\\}(, |\\})"
		assert.Regexp(t, pattern, out)
	}
	assert.Equal(t, commaCount, strings.Count(out, ","), "Expected %d commas in output, got %d", commaCount, strings.Count(out, ","))

}

func BenchmarkGenericAdd(b *testing.B) {
	set := NewGeneric[int](IntHasher)
	for i := 0; i < b.N; i++ {
		set.Add(i)
	}
}

func BenchmarkGenericUnion(b *testing.B) {
	// Fairly arbitrary choice of using 1000 elements.
	items := 1000
	outOf := 10000
	s1 := genericSetOfSize(items, outOf)
	s2 := genericSetOfSize(items, outOf)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		s1.Union(s2)
	}
}

func BenchmarkGenericDifference(b *testing.B) {
	// Fairly arbitrary choice of using 1000 elements out of 10000,
	// so there will be some overlap but not a lot.
	items := 1000
	outOf := 10000
	s1 := genericSetOfSize(items, outOf)
	s2 := genericSetOfSize(items, outOf)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		s1.Difference(s2)
	}
}

func BenchmarkGenericIntersection(b *testing.B) {
	// Fairly arbitrary choice of using 1000 elements out of 10000,
	// so there will be some overlap but not a lot.
	items := 1000
	outOf := 10000
	s1 := genericSetOfSize(items, outOf)
	s2 := genericSetOfSize(items, outOf)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		s1.Intersection(s2)
	}
}

func BenchmarkGenericIsSubsetOf(b *testing.B) {
	// Fairly arbitrary choice of using 1000 elements out of 10000,
	// so there will be some overlap but not a lot.
	items := 1000
	outOf := 10000
	s1 := genericSetOfSize(items, outOf)
	s2 := genericSetOfSize(items, outOf)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		s1.IsSubsetOf(s2)
	}
}

func BenchmarkGenericItems(b *testing.B) {
	s := genericSetOfSize(1000, 10000)
	b.ResetTimer()

	for i := 0; i < b.N; i++ {
		s.ItemSlice()
	}
}

func BenchmarkGenericPowersetSubsetOfSizeIterator(b *testing.B) {
	set := genericSetOfSize(32, 1000)

	// The set contains 32 items, we care about those subsets
	// containing 6, of which there are about 2^{20}
	subsetSize := 6

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		// Discard all values
		processor := func(_ *Generic[int]) bool {
			return true
		}

		set.PowersetSubsetOfSizeIterator(processor, subsetSize)
	}

}

func genericSetOfSize(size int, upper int) *Generic[int] {
	set := NewGeneric[int](IntHasher)

	// Might result in a slightly smaller set due to collisions,
	// but fairly unlikely on a 64 bit platform with 'normal' set
	// sizes.
	for i := 0; i < size; i++ {
		set.Add(rand.Intn(upper))
	}

	return set
}
