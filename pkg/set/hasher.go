package set

import (
	"encoding/binary"
	"hash"
	"slices"
)

// ItemHasher hashes an item of type `T` using the provided hash function.
//
// It should use the passed-in hash instance as-is, writing additional bytes to it.
//
// Implementations should (nigh-certainly) not call `.Reset()` on the hash function,
// especially as they might be only one of many called ItemHasher implementations in
// the case of e.g. nested sets.
//
// Implementations should return the result of calling `.Sum64()` on the hash instance,
// but should ensure that the state of the hash instance is not reset to allow chaining.
type ItemHasher[T any] func(T, hash.Hash64) uint64

// IntHasher hashes native `int` types.
func IntHasher(item int, hashFn hash.Hash64) uint64 {
	// 8 byte domain separation
	hashFn.Write([]byte("integer!"))

	// Whatever int we have, it'll certainly fit into a 64-bit one.
	buf := make([]byte, 8)
	binary.LittleEndian.PutUint64(buf, uint64(item))
	hashFn.Write(buf)

	return hashFn.Sum64()
}

// Hasher hashes sets of any type.
func Hasher[T any](item Set[T], hashFn hash.Hash64) uint64 {
	// 8 byte domain separation
	hashFn.Write([]byte("set of t"))

	innerHashValues := make([]uint64, item.Size())
	for idx, inner := range item.Items() {
		innerHashValues[idx] = item.hashItem(inner)
	}
	// We sort the hash values rather than our items as this allows us to
	// work with items which cannot be sorted by Go natively.
	slices.Sort(innerHashValues)

	// Allocate one sufficiently sized buffer to hold all hashes, rather
	// than one buffer per iteration.
	buf := make([]byte, 8*len(innerHashValues))
	for idx, innerHashValue := range innerHashValues {
		binary.LittleEndian.PutUint64(buf[idx*8:(idx+1)*8], innerHashValue)
	}
	hashFn.Write(buf)

	return hashFn.Sum64()
}
