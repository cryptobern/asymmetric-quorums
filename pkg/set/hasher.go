package set

import (
	"encoding/binary"
	"hash/maphash"
)

// IntHasher hashes native `int` types.
func IntHasher(item int, hashFn maphash.Hash) uint64 {
	// Whatever int we have, it'll certainly fit into a 64-bit one.
	buf := make([]byte, 8)
	binary.LittleEndian.PutUint64(buf, uint64(item))

	hashFn.Write(buf)
	return hashFn.Sum64()
}

// Hasher hashes sets of any type.
func Hasher[T any](item Set[T], hashFn maphash.Hash) uint64 {
	// TODO sort items
	for _, inner := range item.Items() {
		innerHashValue := item.hashItem(inner)

		buf := make([]byte, 8)
		binary.LittleEndian.PutUint64(buf, innerHashValue)

		hashFn.Write(buf)

	}

	return hashFn.Sum64()
}
