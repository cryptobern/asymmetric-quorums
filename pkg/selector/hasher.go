package selector

import (
	"encoding/binary"
	"hash"
	"hash/fnv"

	"gitlab.inf.unibe.ch/crypto/2023.asymmetric.consensus/asymmetric-quorums/pkg/process"
	"gitlab.inf.unibe.ch/crypto/2023.asymmetric.consensus/asymmetric-quorums/pkg/set"
)

// Hasher hashes anything implementing the Selector interface.
func Hasher(item Selector, hashFn hash.Hash64) uint64 {
	return item.Hash(hashFn)
}

// ExplicitHasher hashes explicit selectors.
func ExplicitHasher(item *Explicit, hashFn hash.Hash64) uint64 {
	buf := make([]byte, 9)
	buf[0] = set.SelectorExplicitDomainSeparation

	processesHash := process.SetHasher(*item.processes, fnv.New64())
	binary.LittleEndian.PutUint64(buf[1:9], processesHash)

	hashFn.Write(buf)

	return hashFn.Sum64()
}

// ThresholdHasher hashes explicit selectors.
func ThresholdHasher(item *Threshold, hashFn hash.Hash64) uint64 {
	buf := make([]byte, 17)
	buf[0] = set.SelectorThresholdDomainSeparation

	binary.LittleEndian.PutUint64(buf[1:9], uint64(item.anyOf))

	processesHash := process.SetHasher(*item.processes, fnv.New64())
	binary.LittleEndian.PutUint64(buf[9:17], processesHash)

	hashFn.Write(buf)

	return hashFn.Sum64()
}

// NestedHasher hashes explicit selectors.
func NestedHasher(item *Nested, hashFn hash.Hash64) uint64 {
	buf := make([]byte, 17)
	buf[0] = set.SelectorNestedDomainSeparation

	binary.LittleEndian.PutUint64(buf[1:9], uint64(item.anyOf))

	processesHash := set.GenericHasher(item.inner, fnv.New64())
	binary.LittleEndian.PutUint64(buf[9:17], processesHash)

	hashFn.Write(buf)

	return hashFn.Sum64()
}
