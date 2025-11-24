package set

import (
	"math/big"
	"math/rand"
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
		assert.ElementsMatch(t, set.ItemSlice(), []uint64{1, 2, 64, 65, 128})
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
		assert.ElementsMatch(t, set.ItemSlice(), []uint64{1, 2, 3})
	}
}

func TestBitmapClone(t *testing.T) {
	set := NewBitmap(1, 2, 64)
	clone := set.Clone()
	assert.True(t, set.IsEqual(clone))

	clone.Add(128)
	assert.Equal(t, 3, set.Size())
	assert.Equal(t, 4, clone.Size())
	assert.False(t, set.IsEqual(clone))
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
	assert.ElementsMatch(t, set.ItemSlice(), []uint64{1})

	// Chosen to be at end of first uint64
	set.Add(63)
	assert.ElementsMatch(t, set.ItemSlice(), []uint64{1, 63})
	assert.Len(t, set.bitmaps, 1)

	// And at start of next uint64
	set.Add(64)
	assert.ElementsMatch(t, set.ItemSlice(), []uint64{1, 63, 64})
	assert.Len(t, set.bitmaps, 2)

	// Adding existing element
	set.Add(1)
	assert.ElementsMatch(t, set.ItemSlice(), []uint64{1, 63, 64})

	set.Add(2, 3, 1024)
	assert.ElementsMatch(t, set.ItemSlice(), []uint64{1, 2, 3, 63, 64, 1024})
}

func TestBitmapRemove(t *testing.T) {
	set := NewBitmap(1, 2, 63, 64, 1024)

	// Removing existing element
	set.Remove(2)
	assert.ElementsMatch(t, set.ItemSlice(), []uint64{1, 63, 64, 1024})

	// Removing nonexisting element
	set.Remove(5)
	assert.ElementsMatch(t, set.ItemSlice(), []uint64{1, 63, 64, 1024})

	// Removing mixture of existing and nonexisting elements
	set.Remove(64, 65, 1024)
	assert.ElementsMatch(t, set.ItemSlice(), []uint64{1, 63})

	// Removing element past the end of the bitmap's allocated area
	set.Remove(10000)
	assert.ElementsMatch(t, set.ItemSlice(), []uint64{1, 63})
}

func TestBitmapContains(t *testing.T) {
	set := NewBitmap(1, 2, 63, 64, 1024)

	// Existing elements
	assert.True(t, set.Contains(1))
	assert.True(t, set.Contains(2))
	assert.True(t, set.Contains(63, 64, 1024))

	// Missing elements
	assert.False(t, set.Contains(3))
	assert.False(t, set.Contains(3, 15, 111))

	// Element outside of allocated range
	assert.False(t, set.Contains(65535))

	// Mixture of existing and missing elements
	assert.False(t, set.Contains(1, 2, 3))
}

func TestBitmapIsEqual(t *testing.T) {
	// Equal to itself
	{
		set := NewBitmap(1, 2, 64)
		assert.True(t, set.IsEqual(set))
	}

	// Equal
	{
		setA := NewBitmap(1, 2, 64)
		setB := NewBitmap(1, 2, 64)
		assert.True(t, setA.IsEqual(setB))
		assert.True(t, setB.IsEqual(setA))
	}

	// Not equal, same length
	{
		setA := NewBitmap(1, 2, 64, 129, 142, 255, 256)
		setB := NewBitmap(1, 2, 64, 128, 142, 255, 256)
		assert.False(t, setA.IsEqual(setB))
		assert.False(t, setB.IsEqual(setA))
	}

	// Not equal, setA shorter than setB
	{
		setA := NewBitmap(1, 2, 64)
		setB := NewBitmap(1, 2, 64, 128)
		assert.False(t, setA.IsEqual(setB))
		assert.False(t, setB.IsEqual(setA))
	}

	// Not equal, setA longer than setB
	{
		setA := NewBitmap(1, 2, 64, 128)
		setB := NewBitmap(1, 2, 64)
		assert.False(t, setA.IsEqual(setB))
		assert.False(t, setB.IsEqual(setA))
	}
}

func TestBitmapWipe(t *testing.T) {
	set := NewBitmap(1, 2, 64, 1024)
	set.Wipe()

	assert.True(t, set.IsEmpty())
	assert.Equal(t, 17, len(set.bitmaps))
}

func TestBitmapUnion(t *testing.T) {
	setA := NewBitmap(1, 2, 63, 64, 1024)
	setB := NewBitmap(1, 3, 64, 65, 65535)
	expected := NewBitmap(1, 2, 3, 63, 64, 65, 1024, 65535)

	union := setA.Union(setB)
	assert.True(t, union.IsEqual(expected))

	union = setB.Union(setA)
	assert.True(t, union.IsEqual(expected))
}

func TestBitmapInplaceUnion(t *testing.T) {
	setA := NewBitmap(1, 2, 63, 64, 1024)
	setB := NewBitmap(1, 3, 64, 65, 65535)
	expected := NewBitmap(1, 2, 3, 63, 64, 65, 1024, 65535)

	setA.InplaceUnion(setB)
	assert.True(t, setA.IsEqual(expected), "Got items %+v", setA.ItemSlice())
	// setB should not have been modified
	assert.True(t, setB.IsEqual(NewBitmap(1, 3, 64, 65, 65535)))
}

func TestBitmapIntersection(t *testing.T) {
	setA := NewBitmap(1, 2, 63, 64, 1024)
	setB := NewBitmap(1, 3, 64, 65, 65535)
	expected := NewBitmap(1, 64)

	intersection := setA.Intersection(setB)
	assert.True(t, intersection.IsEqual(expected))

	intersection = setB.Intersection(setA)
	assert.True(t, intersection.IsEqual(expected))
}

func TestBitmapIntersectionSize(t *testing.T) {
	setA := NewBitmap(1, 2, 63, 64, 1024)
	setB := NewBitmap(1, 3, 64, 65, 65535)
	expected := 2

	assert.Equal(t, expected, setA.IntersectionSize(setB))
	assert.Equal(t, expected, setB.IntersectionSize(setA))

	assert.Equal(t, 5, setA.IntersectionSize(setA))
	assert.Equal(t, 5, setB.IntersectionSize(setB))
}

func TestBitmapInplaceIntersection(t *testing.T) {
	// setA is shorter
	{
		setA := NewBitmap(1, 2, 63, 64, 1024)
		setB := NewBitmap(1, 3, 64, 65, 65535)
		expected := NewBitmap(1, 64)

		setA.InplaceIntersection(setB)
		assert.True(t, setA.IsEqual(expected))
		// setB should not have been changed
		assert.True(t, setB.IsEqual(NewBitmap(1, 3, 64, 65, 65535)))
	}

	// setA is longer
	{
		setA := NewBitmap(1, 3, 64, 65, 65535)
		setB := NewBitmap(1, 2, 63, 64, 1024)
		expected := NewBitmap(1, 64)

		setA.InplaceIntersection(setB)
		assert.True(t, setA.IsEqual(expected))
		// setB should not have been changed
		assert.True(t, setB.IsEqual(NewBitmap(1, 2, 63, 64, 1024)))
	}
}

func TestBitmapDifference(t *testing.T) {
	setA := NewBitmap(1, 2, 63, 64, 1024)
	setB := NewBitmap(1, 3, 64, 65, 65535)

	// A \ B
	{
		expected := NewBitmap(2, 63, 1024)
		difference := setA.Difference(setB)
		assert.True(t, expected.IsEqual(difference))
	}

	// B \ A
	{
		expected := NewBitmap(3, 65, 65535)
		difference := setB.Difference(setA)
		assert.True(t, expected.IsEqual(difference))
	}

}

func TestBitmapInplaceDifference(t *testing.T) {
	// A \ B
	{
		setA := NewBitmap(1, 2, 63, 64, 1024)
		setB := NewBitmap(1, 3, 64, 65, 65535)
		expected := NewBitmap(2, 63, 1024)

		setA.InplaceDifference(setB)
		assert.True(t, setA.IsEqual(expected))
		// setB should not have been changed
		assert.True(t, setB.IsEqual(NewBitmap(1, 3, 64, 65, 65535)))
	}

	// B \ A
	{
		setA := NewBitmap(1, 2, 63, 64, 1024)
		setB := NewBitmap(1, 3, 64, 65, 65535)
		expected := NewBitmap(3, 65, 65535)

		setB.InplaceDifference(setA)
		assert.True(t, setB.IsEqual(expected))
		// setA should not have been changed
		assert.True(t, setA.IsEqual(NewBitmap(1, 2, 63, 64, 1024)))
	}

}

func TestBitmapSymmetricDifference(t *testing.T) {
	setA := NewBitmap(1, 2, 63, 64, 1024)
	setB := NewBitmap(1, 3, 64, 65, 65535)
	expected := NewBitmap(2, 3, 63, 65, 1024, 65535)

	assert.True(t, setA.SymmetricDifference(setB).IsEqual(expected))
	assert.True(t, setB.SymmetricDifference(setA).IsEqual(expected))

}

func TestBitmapIsSubsetOf(t *testing.T) {
	setA := NewBitmap(1, 2, 3, 4, 64, 1024)

	// Proper subset
	{
		setB := NewBitmap(2, 64, 1024)
		assert.True(t, setB.IsSubsetOf(setA))
	}

	// Equality
	{
		setB := NewBitmap(1, 2, 3, 4, 64, 1024)
		assert.True(t, setA.IsSubsetOf(setB))
		assert.True(t, setB.IsSubsetOf(setA))

	}

	// Contains surplus elements
	{
		setB := NewBitmap(2, 64, 1024, 30000)
		assert.False(t, setB.IsSubsetOf(setA))
	}

	// No intersection at all
	{
		setB := NewBitmap(0, 30000, 102464535)
		assert.False(t, setB.IsSubsetOf(setA))
	}

}

func TestBitmapIsEmpty(t *testing.T) {
	// Empty set
	{
		set := NewBitmap()
		assert.True(t, set.IsEmpty())
	}

	// Empty set even if huge capacity
	{
		set := NewBitmapWithCapacity(1024)
		assert.True(t, set.IsEmpty())
	}

	// Not empty
	{
		set := NewBitmap(1, 2, 64, 1024)
		assert.False(t, set.IsEmpty())
	}
}

func TestBitmapPowerset(t *testing.T) {
	set := NewBitmap(1, 2, 64, 1024)
	expected := []Bitmap{
		*NewBitmap(),

		*NewBitmap(1),
		*NewBitmap(2),
		*NewBitmap(64),
		*NewBitmap(1024),

		*NewBitmap(1, 2),
		*NewBitmap(1, 64),
		*NewBitmap(1, 1024),

		*NewBitmap(2, 64),
		*NewBitmap(2, 1024),

		*NewBitmap(64, 1024),

		*NewBitmap(1, 2, 64),
		*NewBitmap(1, 2, 1024),
		*NewBitmap(1, 64, 1024),

		*NewBitmap(2, 64, 1024),

		*NewBitmap(1, 2, 64, 1024),
	}

	out := set.Powerset()
	checkSlicesOfBitmapsAreEqual(t, expected, out)
}

func TestBitmapPowersetIterator(t *testing.T) {
	set := NewBitmap(1, 2, 64, 1024)
	expected := []Bitmap{
		*NewBitmap(),

		*NewBitmap(1),
		*NewBitmap(2),
		*NewBitmap(64),
		*NewBitmap(1024),

		*NewBitmap(1, 2),
		*NewBitmap(1, 64),
		*NewBitmap(1, 1024),

		*NewBitmap(2, 64),
		*NewBitmap(2, 1024),

		*NewBitmap(64, 1024),

		*NewBitmap(1, 2, 64),
		*NewBitmap(1, 2, 1024),
		*NewBitmap(1, 64, 1024),

		*NewBitmap(2, 64, 1024),

		*NewBitmap(1, 2, 64, 1024),
	}

	out := make([]Bitmap, 0)
	// Collect all values
	collector := func(subset *Bitmap) bool {
		out = append(out, *subset)
		return true
	}
	set.PowersetIterator(collector)

	checkSlicesOfBitmapsAreEqual(t, expected, out)
}

func TestBitmapPowersetIteratorEarlyExit(t *testing.T) {
	set := NewBitmap(1, 2, 64, 1024)

	out := make([]Bitmap, 0)
	// Collect up to six values.
	collector := func(subset *Bitmap) bool {
		out = append(out, *subset)
		return len(out) < 6
	}
	set.PowersetIterator(collector)

	assert.Len(t, out, 6)
}

func TestBitmapPowersetSubsetOfSizeIterator(t *testing.T) {
	// Less than 64 items
	{
		set := NewBitmap(1, 2, 8, 128)
		sizeFilter := 3
		expected := []Bitmap{
			*NewBitmap(1, 2, 8),
			*NewBitmap(1, 2, 128),
			*NewBitmap(1, 8, 128),
			*NewBitmap(2, 8, 128),
		}

		out := make([]Bitmap, 0)
		// Collect all values
		collector := func(subset *Bitmap) bool {
			out = append(out, *subset)
			return true
		}
		set.PowersetSubsetOfSizeIterator(collector, sizeFilter)

		checkSlicesOfBitmapsAreEqual(t, expected, out)
	}

	// More than 64 items
	{
		set := NewBitmap()
		for i := range 128 {
			set.Add(uint64(i))
		}
		sizeFilter := 3

		count := 0
		counter := func(_ *Bitmap) bool {
			count++
			return true
		}
		// \binom(128, 3) = 341_376
		set.PowersetSubsetOfSizeIterator(counter, sizeFilter)
		assert.Equal(t, 341_376, count)

	}
}

func TestBitmapPowersetSubsetOfSizeIterator64(t *testing.T) {
	// Less than 64 items
	{
		set := NewBitmap(1, 2, 8, 128)
		sizeFilter := 3
		expected := []Bitmap{
			*NewBitmap(1, 2, 8),
			*NewBitmap(1, 2, 128),
			*NewBitmap(1, 8, 128),
			*NewBitmap(2, 8, 128),
		}

		out := make([]Bitmap, 0)
		// Collect all values
		collector := func(subset *Bitmap) bool {
			out = append(out, *subset)
			return true
		}
		err := set.PowersetSubsetOfSizeIterator64(collector, sizeFilter)
		assert.NoError(t, err)

		checkSlicesOfBitmapsAreEqual(t, expected, out)
	}

	// More than 64 items
	{
		set := NewBitmap()
		for i := range 65 {
			set.Add(uint64(i))
		}
		sizeFilter := 3

		count := 0
		counter := func(_ *Bitmap) bool {
			count++
			return true
		}
		err := set.PowersetSubsetOfSizeIterator64(counter, sizeFilter)
		assert.Error(t, err)
	}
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

func TestBitmapFreeze(t *testing.T) {
	set := NewBitmap(1, 2, 3)
	other := NewBitmap(4, 5, 6)

	set.Freeze()
	assert.True(t, set.IsFrozen())

	assert.Panics(t, func() {
		set.InplaceDifference(other)
	})

	assert.Panics(t, func() {
		set.InplaceUnion(other)
	})

	assert.Panics(t, func() {
		set.InplaceIntersection(other)
	})

	assert.Panics(t, func() {
		set.Add(5)
	})

	assert.Panics(t, func() {
		set.Remove(7)
	})

	assert.Panics(t, func() {
		set.Wipe()
	})

	set.Unfreeze()
	assert.False(t, set.IsFrozen())
}

func TestBitmapString(t *testing.T) {
	set := NewBitmap(1, 2, 4, 8, 16, 32, 64, 128)

	assert.Equal(t, "{1, 2, 4, 8, 16, 32, 64, 128}", set.String())
}

func BenchmarkBitmapAdd(b *testing.B) {
	set := NewBitmap()
	for i := 0; i < b.N; i++ {
		set.Add(uint64(i))
	}
}

func BenchmarkBitmapUnion(b *testing.B) {
	// Fairly arbitrary choice of using 1000 elements.
	items := uint64(1000)
	outOf := uint64(10000)
	s1 := bitmapSetOfSize(items, outOf)
	s2 := bitmapSetOfSize(items, outOf)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		s1.Union(s2)
	}
}

func BenchmarkBitmapInplaceUnion(b *testing.B) {
	// Fairly arbitrary choice of using 1000 elements.
	items := uint64(1000)
	outOf := uint64(10000)
	s1 := bitmapSetOfSize(items, outOf)
	s2 := bitmapSetOfSize(items, outOf)

	s1Data := make([]uint64, len(s1.bitmaps))
	copy(s1Data, s1.bitmaps)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		s1.InplaceUnion(s2)
		copy(s1.bitmaps, s1Data)
	}
}

func BenchmarkBitmapDifference(b *testing.B) {
	// Fairly arbitrary choice of using 1000 elements out of 10000,
	// so there will be some overlap but not a lot.
	items := uint64(1000)
	outOf := uint64(10000)
	s1 := bitmapSetOfSize(items, outOf)
	s2 := bitmapSetOfSize(items, outOf)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		s1.Difference(s2)
	}
}

func BenchmarkBitmapInplaceDifference(b *testing.B) {
	// Fairly arbitrary choice of using 1000 elements out of 10000,
	// so there will be some overlap but not a lot.
	items := uint64(1000)
	outOf := uint64(10000)
	s1 := bitmapSetOfSize(items, outOf)
	s2 := bitmapSetOfSize(items, outOf)

	s1Data := make([]uint64, len(s1.bitmaps))
	copy(s1Data, s1.bitmaps)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		s1.InplaceDifference(s2)
		copy(s1.bitmaps, s1Data)
	}
}

func BenchmarkBitmapIntersection(b *testing.B) {
	// Fairly arbitrary choice of using 1000 elements out of 10000,
	// so there will be some overlap but not a lot.
	items := uint64(1000)
	outOf := uint64(10000)
	s1 := bitmapSetOfSize(items, outOf)
	s2 := bitmapSetOfSize(items, outOf)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		s1.Intersection(s2)
	}
}

func BenchmarkBitmapInplaceIntersection(b *testing.B) {
	// Fairly arbitrary choice of using 1000 elements out of 10000,
	// so there will be some overlap but not a lot.
	items := uint64(1000)
	outOf := uint64(10000)
	s1 := bitmapSetOfSize(items, outOf)
	s2 := bitmapSetOfSize(items, outOf)

	s1Data := make([]uint64, len(s1.bitmaps))
	copy(s1Data, s1.bitmaps)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		s1.InplaceIntersection(s2)
		copy(s1.bitmaps, s1Data)
	}
}

func BenchmarkBitmapIsSubsetOf(b *testing.B) {
	// Fairly arbitrary choice of using 1000 elements out of 10000,
	// so there will be some overlap but not a lot.
	items := uint64(1000)
	outOf := uint64(10000)
	s1 := bitmapSetOfSize(items, outOf)
	s2 := bitmapSetOfSize(items, outOf)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		s1.IsSubsetOf(s2)
	}
}

func BenchmarkBitmapPowersetSubsetOfSizeIterator(b *testing.B) {
	// We stick with a number of processes which fit into a single uint64
	set := NewBitmap()
	for i := range 32 {
		set.Add(uint64(i * 2))
	}

	// The set contains 32 items, we care about those subsets
	// containing 6, of which there are about 2^{20} ~= 900k.
	subsetSize := 6

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		// Discard all values
		processor := func(_ *Bitmap) bool {
			return true
		}

		set.PowersetSubsetOfSizeIterator(processor, subsetSize)
	}
}

func BenchmarkBitmapPowersetSubsetOfSizeIterator64(b *testing.B) {
	// We stick with a number of processes which fit into a single uint64
	set := NewBitmap()
	for i := range 32 {
		set.Add(uint64(i * 2))
	}

	// The set contains 32 items, we care about those subsets
	// containing 6, of which there are about 2^{20} ~= 900k.
	subsetSize := 6

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		// Discard all values
		processor := func(_ *Bitmap) bool {
			return true
		}

		err := set.PowersetSubsetOfSizeIterator64(processor, subsetSize)
		assert.NoError(b, err)
	}
}

func bitmapSetOfSize(size uint64, upper uint64) *Bitmap {
	set := NewBitmapWithCapacity(upper)

	// Might result in a slightly smaller set due to collisions,
	// but fairly unlikely on a 64 bit platform with 'normal' set
	// sizes.
	for range size {
		set.Add(uint64(rand.Intn(int(upper))))
	}

	return set
}

// checkSlicesOfBitmapsAreEqual checks whether the two slices contain the same bitmap sets.
//
// It is similar to assert.ElementsMatch, except it uses `Bitmap.IsEqual()` to check equality
// rather than the `==` operator.
// Bitmap sets cannot be compared via `==` as two 'equal' sets may differ in the number
// of underlying uint64s, as long as the extra ones are 0.
func checkSlicesOfBitmapsAreEqual(t *testing.T, expected []Bitmap, other []Bitmap) {
	assert.Len(t, other, len(expected))

	for _, expectedSet := range expected {
		foudMatchingSet := false
		for _, subset := range other {
			if expectedSet.IsEqual(&subset) {
				foudMatchingSet = true
				break
			}
		}

		assert.True(t, foudMatchingSet, "Expected to find set matching %s in powerset", expectedSet)
	}
}

func TestNewPermutationIterator(t *testing.T) {
	it := NewPermutationIterator(1)
	expected := big.NewInt(1)
	assert.Equal(t, 0, it.initial.Cmp(expected))
	assert.Nil(t, it.current)

	it = NewPermutationIterator(3)
	expected = big.NewInt(1 + 2 + 4)
	assert.Equal(t, 0, it.initial.Cmp(expected))
	assert.Nil(t, it.current)

	it = NewPermutationIterator(5)
	expected = big.NewInt(1 + 2 + 4 + 8 + 16)
	assert.Equal(t, 0, it.initial.Cmp(expected))
	assert.Nil(t, it.current)

	it = NewPermutationIterator(10)
	expected = big.NewInt(1 + 2 + 4 + 8 + 16 + 32 + 64 + 128 + 256 + 512)
	assert.Equal(t, 0, it.initial.Cmp(expected))
	assert.Nil(t, it.current)
}

func TestPermutationIteratorNext(t *testing.T) {
	// Starting with 0b0...01
	{
		it := NewPermutationIterator(1)
		expected := big.NewInt(1)

		for range 256 {
			assert.True(t, it.Next())
			assert.Equal(t, 0, it.Value().Cmp(expected))
			expected.Lsh(expected, 1)
		}
	}

	// Starting with 0b0...0111
	{
		it := NewPermutationIterator(3)
		expected := []int64{
			0b000111,
			0b001011,
			0b001101,
			0b001110,
			0b010011,
			0b010101,
			0b010110,
			0b011001,
			0b011010,
			0b011100,
			0b100011,
			0b100101,
			0b100110,
			0b101001,
			0b101010,
			0b101100,
			0b110001,
		}
		for i := range expected {
			assert.True(t, it.Next())
			assert.Equal(t, 0, it.Value().Cmp(big.NewInt(expected[i])))
		}
	}

	// Starting with 0b01...1
	{
		// 2^63 - 1
		it := NewPermutationIterator(63)
		for i := range 64 {
			assert.True(t, it.Next())

			expected := big.NewInt(1)
			expected.Lsh(expected, 64).Sub(expected, big.NewInt(1)) // 2^64 - 1 (== max.Uint64)

			difference := big.NewInt(1)
			difference.Lsh(difference, uint(64-i-1)) // 2^{64 - i - 1}

			expected.Sub(expected, difference) // expected = math.MaxUint64 - 2^{64 - i - 1}

			assert.Equal(t, 0, it.Value().Cmp(expected))
		}
	}
}

func TestNewPermutationIterator64(t *testing.T) {
	// Happy case
	{
		it, err := NewPermutationIterator64(1)
		assert.NoError(t, err)
		assert.Equal(t, uint64(1), it.initial)

		it, err = NewPermutationIterator64(3)
		assert.NoError(t, err)
		assert.Equal(t, uint64(1+2+4), it.initial)

		it, err = NewPermutationIterator64(5)
		assert.NoError(t, err)
		assert.Equal(t, uint64(1+2+4+8+16), it.initial)

		it, err = NewPermutationIterator64(10)
		assert.NoError(t, err)
		assert.Equal(t, uint64(1+2+4+8+16+32+64+128+256+512), it.initial)
	}

	// Error case
	{
		_, err := NewPermutationIterator64(65)
		assert.Error(t, err)

		_, err = NewPermutationIterator64(-5)
		assert.Error(t, err)

		_, err = NewPermutationIterator64(0)
		assert.Error(t, err)
	}
}

func TestPermutationIterator64Next(t *testing.T) {
	// Starting with 0b0...01
	{
		it, err := NewPermutationIterator64(1)
		assert.NoError(t, err)
		expected := uint64(1)

		for range 64 {
			assert.True(t, it.Next())
			assert.Equal(t, expected, *it.Value())
			expected = expected << 1
		}
	}

	// Starting with 0b0...0111
	{
		it, err := NewPermutationIterator64(3)
		assert.NoError(t, err)
		expected := []uint64{
			0b000111,
			0b001011,
			0b001101,
			0b001110,
			0b010011,
			0b010101,
			0b010110,
			0b011001,
			0b011010,
			0b011100,
			0b100011,
			0b100101,
			0b100110,
			0b101001,
			0b101010,
			0b101100,
			0b110001,
		}
		for i := range expected {
			assert.True(t, it.Next())
			assert.Equal(t, expected[i], *it.Value())
		}
	}

	// Starting with 0b01...1
	{
		// 2^63 - 1
		it, err := NewPermutationIterator64(63)
		assert.NoError(t, err)
		for i := range 64 {
			assert.True(t, it.Next())

			expected := ^uint64(0)                    // 2^64 - 1
			difference := (uint64(1) << (64 - i - 1)) // 2^{64 - i - 1}
			expected -= difference

			assert.Equal(t, expected, *it.Value())
		}
	}
}

func TestPermutationIterator64Value(t *testing.T) {
	// Initial `.Value()` should be `nil`.
	it, err := NewPermutationIterator64(3)
	assert.NoError(t, err)
	assert.Nil(t, it.Value())

	it.Next()
	assert.NotNil(t, it.Value())
}

func BenchmarkPermutationIterator(b *testing.B) {
	// We'll emulate a 5-out-of-30 selector.
	it := NewPermutationIterator(5)
	upto := big.NewInt(1)
	upto.Lsh(upto, 30)

	for _ = range b.N {
		// If we leave this one out, it's way too fast, seemingly optimized away?
		it.Reset()

		for it.Next() && (it.Value().Cmp(upto) == -1) {
			_ = it.Value()
		}
	}
}

func BenchmarkPermutationIterator64(b *testing.B) {
	// We'll emulate a 5-out-of-30 selector.
	it, err := NewPermutationIterator64(5)
	assert.NoError(b, err)
	upto := uint64(1) << 30

	for _ = range b.N {
		// If we leave this one out, it leads to a null-pointer dereference in
		// *it.Value() below. No clue why.
		it.Reset()
		for it.Next() && (*it.Value() < upto) {
			_ = it.Value()
		}
	}
}
