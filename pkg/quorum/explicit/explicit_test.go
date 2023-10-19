package explicit

import (
	"encoding/binary"
	"hash/fnv"
	"testing"

	"github.com/stretchr/testify/assert"
	"gitlab.inf.unibe.ch/crypto/2023.asymmetric.consensus/asymmetric-quorums/pkg/process"
	"gitlab.inf.unibe.ch/crypto/2023.asymmetric.consensus/asymmetric-quorums/pkg/quorum"
	"gitlab.inf.unibe.ch/crypto/2023.asymmetric.consensus/asymmetric-quorums/pkg/set"
)

func TestHasher(t *testing.T) {
	proc1 := &process.TestProcess{ManualID: 1}
	proc2 := &process.TestProcess{ManualID: 42}
	proc3 := &process.TestProcess{ManualID: 200}

	quo1 := New(proc1, proc2)
	quo2 := New(proc1, proc3)

	assert.Equal(t, Hasher(quo1, fnv.New64()), Hasher(New(proc1, proc2), fnv.New64()))
	assert.Equal(t, Hasher(quo2, fnv.New64()), Hasher(quo2, fnv.New64()))
	assert.NotEqual(t, Hasher(quo1, fnv.New64()), Hasher(quo2, fnv.New64()))
}

func TestHasherInternals(t *testing.T) {
	// Will only use one process so I don't have to worry about the order of their hashes.
	// That behaviour is tested by the set hasher's unit tests anyway.
	proc1 := &process.TestProcess{ManualID: 1}
	quo := New(proc1)

	hashFn := fnv.New64()

	hashFn.Write([]byte{0x03})

	buf := make([]byte, 8)
	binary.LittleEndian.PutUint64(buf, set.GenericHasher[process.Process](*quo.processes, fnv.New64()))
	hashFn.Write(buf)

	assert.Equal(t, hashFn.Sum64(), Hasher(quo, fnv.New64()))
}

func TestNewSet(t *testing.T) {
	proc1 := &process.TestProcess{ManualID: 1}
	proc2 := &process.TestProcess{ManualID: 42}
	proc3 := &process.TestProcess{ManualID: 27}
	quorum1 := New(proc1, proc2)
	quorum2 := New(proc1, proc3)
	quorum3 := New(proc1, proc2, proc3)

	set := NewSet(quorum1, quorum2)

	assert.Equal(t, 2, set.Size())
	assert.True(t, set.Contains(quorum1))
	assert.True(t, set.Contains(quorum2))
	assert.False(t, set.Contains(quorum3))
}

func TestNew(t *testing.T) {
	proc1 := &process.TestProcess{ManualID: 1}
	proc2 := &process.TestProcess{ManualID: 42}

	quo := New(proc1, proc2)

	proc1Other := &process.TestProcess{ManualID: 1}
	proc2Other := &process.TestProcess{ManualID: 42}

	expectedProcesses := []process.Process{
		proc1Other,
		proc2Other,
	}

	assert.ElementsMatch(t, expectedProcesses, quo.processes.Items())
}

func TestImplementsQuorumInterface(t *testing.T) {
	assert.Implements(t, (*quorum.Quorum)(nil), new(Explicit))
}

func TestIsFulfilled(t *testing.T) {
	proc1, proc2, proc3, proc4 := process.TestProcess{ManualID: 1}, process.TestProcess{ManualID: 2}, process.TestProcess{ManualID: 3}, process.TestProcess{ManualID: 4}
	quo := New(&proc1, &proc2, &proc3)

	// Subset of quorum
	assert.False(t, quo.IsFulfilled(set.NewGeneric[process.Process](process.Hasher, &proc1, &proc2)))

	// Subset of quorum with added unrelated processes
	assert.False(t, quo.IsFulfilled(set.NewGeneric[process.Process](process.Hasher, &proc1, &proc2, &proc4)))

	// Equal to quorum
	assert.True(t, quo.IsFulfilled(set.NewGeneric[process.Process](process.Hasher, &proc1, &proc2, &proc3)))

	// Superset of quorum
	assert.True(t, quo.IsFulfilled(set.NewGeneric[process.Process](process.Hasher, &proc1, &proc2, &proc3, &proc4)))
}

func TestContains(t *testing.T) {
	proc1, proc2, proc3, proc4 := process.TestProcess{ManualID: 1}, process.TestProcess{ManualID: 2}, process.TestProcess{ManualID: 3}, process.TestProcess{ManualID: 4}
	quo := New(&proc1, &proc2, &proc3)

	for _, proc := range []process.Process{&proc1, &proc2, &proc3} {
		assert.True(t, quo.Contains(proc))
	}

	assert.False(t, quo.Contains(&proc4))
}

func TestContainsAny(t *testing.T) {
	proc1, proc2, proc3, proc4 := process.TestProcess{ManualID: 1}, process.TestProcess{ManualID: 2}, process.TestProcess{ManualID: 3}, process.TestProcess{ManualID: 4}
	quo := New(&proc1, &proc2)

	assert.False(t, quo.ContainsAny(&proc3, &proc4))

	assert.True(t, quo.ContainsAny(&proc1, &proc3, &proc4))

	assert.True(t, quo.ContainsAny(&proc1, &proc2, &proc4))
}
