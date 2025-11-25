package set

import (
	"hash"
	"hash/fnv"
	"math/rand"
	"testing"

	"github.com/stretchr/testify/assert"
)

// mockHasher 'hashes' integers by returning their value.
//
// This serves as an easy-to-predict hash value for the test of the
// set hasher.
func mockHasher(item int, _ hash.Hash64) uint64 {
	return uint64(item)
}

func TestGenericHasherInternals(t *testing.T) {
	hashFn := fnv.New64()

	set := NewGeneric[int](mockHasher, 1, 0xFF, 0xFFAA, 0xDEADBEEF, 0x0DEADBEEF2)
	// Sorted hash values of its items will thus be in the order as above.
	hashFn.Write([]byte{
		0x01,
		0x01, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00,
		0xFF, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00,
		0xAA, 0xFF, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00,
		0xEF, 0xBE, 0xAD, 0xDE, 0x00, 0x00, 0x00, 0x00,
		0xF2, 0xEE, 0xDB, 0xEA, 0x0D, 0x00, 0x00, 0x00,
	})
	assert.Equal(t, hashFn.Sum64(), GenericHasher(*set, fnv.New64()))

}

func TestGenericHasher(t *testing.T) {
	// The hash value of a set must depend only on its items, but not on
	// the order in which they happen to be returned by the hashmap.
	// The below is not guaranteed to show this, but the chance should be
	// fairly good.

	set1 := *NewGeneric[int](IntHasher)
	set2 := *NewGeneric[int](IntHasher)

	values := make([]int, 1000)
	for i := 0; i < len(values); i++ {
		values[i] = i
	}

	set1.Add(values...)

	// Shuffle values, making it (maybe?) more likely that stuff in
	// the underlying hash map ends up differently.
	rand.Shuffle(len(values), func(i, j int) {
		values[i], values[j] = values[j], values[i]
	})

	set2.Add(values...)

	// Sanity check that they actually contain the same items
	assert.ElementsMatch(t, set1.ItemSlice(), set2.ItemSlice())

	assert.Equal(t, GenericHasher(set1, fnv.New64()), GenericHasher(set2, fnv.New64()))
	assert.NotEqual(t, GenericHasher(set1, fnv.New64()), GenericHasher(*NewGeneric(IntHasher, 22, 44, 66, 88), fnv.New64()))
}

func TestBitmapHasherInternals(t *testing.T) {
	// All fits in one uint64
	{
		hashFn := fnv.New64()
		set := NewBitmap(0, 1, 16, 63)

		hashFn.Write([]byte{
			0x0A,
			0x03, 0x00, 0x01, 0x00, 0x00, 0x00, 0x00, 0x80,
		})
		assert.Equal(t, hashFn.Sum64(), BitmapHasher(*set, fnv.New64()))
	}

	// Some bleeding over into third uint64 with an empyt one inbetween
	{
		hashFn := fnv.New64()
		set := NewBitmap(0, 1, 16, 63, 128, 191)

		hashFn.Write([]byte{
			0x0A,
			0x03, 0x00, 0x01, 0x00, 0x00, 0x00, 0x00, 0x80,
			0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00,
			0x01, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x80,
		})
		assert.Equal(t, hashFn.Sum64(), BitmapHasher(*set, fnv.New64()))
	}

	// Bitmap will have two empty uint64s trailing wich must be cut off
	{
		hashFn := fnv.New64()
		set := NewBitmap(0, 5, 16, 48, 62, 128, 191)
		set.Remove(128, 191)

		hashFn.Write([]byte{
			0x0A,
			0x21, 0x00, 0x01, 0x00, 0x00, 0x00, 0x01, 0x40,
		})
		assert.Equal(t, hashFn.Sum64(), BitmapHasher(*set, fnv.New64()))
	}

	// Empty set
	{
		hashFn := fnv.New64()
		set := NewBitmap()

		hashFn.Write([]byte{
			0x0A,
			0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00,
		})
		assert.Equal(t, hashFn.Sum64(), BitmapHasher(*set, fnv.New64()))
	}
}

func TestBitmapHasher(t *testing.T) {
	// Testing with 1000 random elements
	{
		set1 := *NewBitmap()
		set2 := *NewBitmap()

		values := make([]uint64, 1000)
		for i := 0; i < len(values); i++ {
			values[i] = uint64(i)
		}

		set1.Add(values...)

		// Shuffle for good measure. Should really not have any impact on a bitmap-based set though.
		rand.Shuffle(len(values), func(i, j int) {
			values[i], values[j] = values[j], values[i]
		})

		set2.Add(values...)

		// Sanity check that they actually contain the same items
		assert.ElementsMatch(t, set1.ItemSlice(), set2.ItemSlice())

		assert.Equal(t, BitmapHasher(set1, fnv.New64()), BitmapHasher(set2, fnv.New64()))
		assert.NotEqual(t, BitmapHasher(set1, fnv.New64()), BitmapHasher(*NewBitmap(22, 44, 66, 88), fnv.New64()))
	}

	// Testing with bitmaps which differ at first but end up equal after manipulations
	{
		set1 := NewBitmap(1, 2, 64, 128, 1024)
		set2 := NewBitmap(2, 64, 1025, 10000)

		set1.Remove(1, 128)
		set1.Add(1025)
		set2.Add(1024)
		set2.Remove(10000)

		hsh1 := BitmapHasher(*set1, fnv.New64())
		hsh2 := BitmapHasher(*set2, fnv.New64())

		assert.Equal(t, hsh1, hsh2)
	}
}

func BenchmarkIntHasher(b *testing.B) {
	// Rather than hashing the same integer b.N times,
	// we'll hash b.N random integers once each.
	// This should be more representative of its performance.
	ints := randIntSlice(b.N)
	b.ResetTimer()

	for i := 0; i < b.N; i++ {
		IntHasher(ints[i], fnv.New64())
	}
}

func BenchmarkGenericHasher(b *testing.B) {
	// We'll hash a set containing 1000 random integers.
	set := *NewGeneric(IntHasher, randIntSlice(1000)...)
	b.ResetTimer()

	for i := 0; i < b.N; i++ {
		GenericHasher(set, fnv.New64())
	}
}

func BenchmarkBitmapHasher(b *testing.B) {
	// We'll hash a set containing 1000 random integers.
	set := *NewBitmap(randUint64Slice(1000)...)
	b.ResetTimer()

	for i := 0; i < b.N; i++ {
		BitmapHasher(set, fnv.New64())
	}
}

// randIntSlice generates a slice containing the requested amount of random integer values.
func randIntSlice(size int) []int {
	out := make([]int, size)

	for i := 0; i < size; i++ {
		out[i] = rand.Int()
	}

	return out
}

// randUint64Slice generates a slice containing the requested amount of random uint64 values.
//
// Uints are limited to the range [0, 100_000] to ensure they don't cause a huge bitmap to be spawned.
func randUint64Slice(size int) []uint64 {
	out := make([]uint64, size)

	for i := 0; i < size; i++ {
		out[i] = uint64(rand.Intn(100000))
	}

	return out
}
