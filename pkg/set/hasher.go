package set

import (
	"encoding/binary"
	"hash"
	"slices"
)

// IntDomainSeparation domain separation byte for integers
const IntDomainSeparation = 0x00

// SetDomainSeparation specifies the domain separation byte for sets
const SetDomainSeparation = 0x01

// QuorumThresholdDomainSeparation specifies the domain separation byte for threshold quorums
const QuorumThresholdDomainSeparation = 0x02

// QuorumExplicitDomainSeparation specifies the domain separation byte for explicit quorums
const QuorumExplicitDomainSeparation = 0x03

// FailproneThresholdDomainSeparation specifies the domain separation byte for threshold failprone sets
const FailproneThresholdDomainSeparation = 0x04

// FailproneExplicitDomainSeparation specifies the domain separation byte for explicit failprone sets
const FailproneExplicitDomainSeparation = 0x05

// ProcessDomainSeparation specifies the domain separation byte for processes
const ProcessDomainSeparation = 0x06

// GuildDomainSeparation specifies the domain separation byte for guilds
const GuildDomainSeparation = 0x07

// NestedDomainSeparation specifies the domain separation byte for nested selectors
const NestedDomainSeparation = 0x08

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
	buf := make([]byte, 9)
	buf[0] = IntDomainSeparation

	// No matter which `int` we have, it'll definitely fit in 8 byte.
	binary.LittleEndian.PutUint64(buf[1:9], uint64(item))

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

	// Allocate one sufficiently sized buffer to hold all hashes, rather
	// than one buffer per iteration.
	buf := make([]byte, 8*len(innerHashValues)+1)
	buf[0] = SetDomainSeparation
	for idx, innerHashValue := range innerHashValues {
		binary.LittleEndian.PutUint64(buf[idx*8+1:(idx+1)*8+1], innerHashValue)
	}
	hashFn.Write(buf)

	return hashFn.Sum64()
}
