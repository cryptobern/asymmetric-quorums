package set

import (
	"encoding/binary"
	"hash"
	"slices"
)

// TODO: Every hasher should probably introduce some kind of domain separation by adding a unique byte / string / ... to the hash input.

// IntHasher hashes native `int` types.
func IntHasher(item int, hashFn hash.Hash64) uint64 {
	// Whatever int we have, it'll certainly fit into a 64-bit one.
	buf := make([]byte, 8)
	binary.LittleEndian.PutUint64(buf, uint64(item))
	hashFn.Write(buf)

	return hashFn.Sum64()
}

// Hasher hashes sets of any type.
func Hasher[T any](item Set[T], hashFn hash.Hash64) uint64 {
	innerHashValues := make([]uint64, item.Size())

	for idx, inner := range item.Items() {
		innerHashValues[idx] = item.hashItem(inner)
	}

	// We sort the hash values rather than our items as this allows us to
	// work with items which cannot be sorted by Go natively.
	slices.Sort(innerHashValues)

	for _, innerHashValue := range innerHashValues {
		buf := make([]byte, 8)
		binary.LittleEndian.PutUint64(buf, innerHashValue)

		hashFn.Write(buf)
	}

	return hashFn.Sum64()
}
