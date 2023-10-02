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
func mockHasher(item int, hashFn hash.Hash64) uint64 {
	return uint64(item)
}

func TestHasherInternals(t *testing.T) {
	hashFn := fnv.New64()

	set := New[int](mockHasher, 1, 0xFF, 0xFFAA, 0xDEADBEEF, 0x0DEADBEEF2)
	// Sorted hash values of its items will thus be in the order as above.
	hashFn.Write([]byte{
		's', 'e', 't', ' ', 'o', 'f', ' ', 't',
		0x01, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00,
		0xFF, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00,
		0xAA, 0xFF, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00,
		0xEF, 0xBE, 0xAD, 0xDE, 0x00, 0x00, 0x00, 0x00,
		0xF2, 0xEE, 0xDB, 0xEA, 0x0D, 0x00, 0x00, 0x00,
	})
	assert.Equal(t, hashFn.Sum64(), Hasher(*set, fnv.New64()))

}

func TestHasher(t *testing.T) {
	// The hash value of a set must depend only on its items, but not on
	// the order in which they happen to be returned by the hashmap.
	// The below is not guaranteed to show this, but the chance should be
	// fairly good.

	set1 := *New[int](IntHasher)
	set2 := *New[int](IntHasher)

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
	assert.ElementsMatch(t, set1.Items(), set2.Items())

	assert.Equal(t, Hasher(set1, fnv.New64()), Hasher(set2, fnv.New64()))
	assert.NotEqual(t, Hasher(set1, fnv.New64()), Hasher(*New(IntHasher, 22, 44, 66, 88), fnv.New64()))
}
