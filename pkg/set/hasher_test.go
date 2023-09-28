package set

import (
	"hash/fnv"
	"math/rand"
	"testing"

	"github.com/stretchr/testify/assert"
)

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

	hashFn := fnv.New64()

	hashFn.Reset()
	hashValue1 := Hasher(set1, hashFn)

	hashFn.Reset()
	hashValue2 := Hasher(set2, hashFn)

	assert.Equal(t, hashValue1, hashValue2)
}
