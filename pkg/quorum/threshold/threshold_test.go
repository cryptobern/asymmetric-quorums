package threshold

import (
	"encoding/binary"
	"hash/fnv"
	"testing"

	"github.com/stretchr/testify/assert"
	"gitlab.inf.unibe.ch/crypto/2023.asymmetric.consensus/asymmetric-quorums/pkg/process"
	"gitlab.inf.unibe.ch/crypto/2023.asymmetric.consensus/asymmetric-quorums/pkg/quorum"
	"gitlab.inf.unibe.ch/crypto/2023.asymmetric.consensus/asymmetric-quorums/pkg/set"
)

func checkedNew(t *testing.T, anyOf int, processes ...process.Process) Threshold {
	quorum, err := New(anyOf, processes...)
	assert.NoError(t, err)
	return quorum
}

func TestHasher(t *testing.T) {
	proc1 := &process.TestProcess{ManualID: 1}
	proc2 := &process.TestProcess{ManualID: 42}
	proc3 := &process.TestProcess{ManualID: 200}

	quo1 := checkedNew(t, 2, proc1, proc2)
	quo2 := checkedNew(t, 2, proc1, proc3)

	assert.Equal(t, Hasher(quo1, fnv.New64()), Hasher(checkedNew(t, 2, proc1, proc2), fnv.New64()))
	assert.Equal(t, Hasher(quo2, fnv.New64()), Hasher(quo2, fnv.New64()))
	assert.NotEqual(t, Hasher(quo1, fnv.New64()), Hasher(quo2, fnv.New64()))
}

func TestHasherInternals(t *testing.T) {
	// Will only use one process so I don't have to worry about the order of their hashes.
	// That behaviour is tested by the set hasher's unit tests anyway.
	proc1 := &process.TestProcess{ManualID: 1}
	quo := checkedNew(t, 1, proc1)

	hashFn := fnv.New64()

	hashFn.Write([]byte{
		'q', 'u', 'o', 'r', 't', 'h', 'r', 'e',
		0x01, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, // anyOf parameter
	})

	buf := make([]byte, 8)
	binary.LittleEndian.PutUint64(buf, set.Hasher(*quo.processes, fnv.New64()))
	hashFn.Write(buf)

	assert.Equal(t, hashFn.Sum64(), Hasher(quo, fnv.New64()))
}

func TestNewSet(t *testing.T) {
	proc1 := &process.TestProcess{ManualID: 1}
	proc2 := &process.TestProcess{ManualID: 42}
	proc3 := &process.TestProcess{ManualID: 27}
	quorum1 := checkedNew(t, 2, proc1, proc2)
	quorum2 := checkedNew(t, 2, proc1, proc3)
	quorum3 := checkedNew(t, 2, proc1, proc2, proc3)

	set := NewSet(quorum1, quorum2)

	assert.Equal(t, 2, set.Size())
	assert.True(t, set.Contains(quorum1))
	assert.True(t, set.Contains(quorum2))
	assert.False(t, set.Contains(quorum3))
}

func TestNewWithTooFewElements(t *testing.T) {
	proc1 := &process.TestProcess{ManualID: 1}
	proc2 := &process.TestProcess{ManualID: 42}
	proc3 := &process.TestProcess{ManualID: 27}
	_, err := New(4, proc1, proc2, proc3)
	assert.Error(t, err)
}

func TestImplementsQuorumInterface(t *testing.T) {
	assert.Implements(t, (*quorum.Quorum)(nil), new(Threshold))
}

func TestIsFulfilled(t *testing.T) {
	processes := getProcesses(5)
	quorum := checkedNew(t, 3, processes...)

	// Less than 3
	subset := process.NewSet(processes[0], processes[3])
	assert.False(t, quorum.IsFulfilled(subset))

	// Exactly 3
	subset = process.NewSet(processes[0], processes[2], processes[3])
	assert.True(t, quorum.IsFulfilled(subset))

	// More than 3
	subset = process.NewSet(processes...)
	assert.True(t, quorum.IsFulfilled(subset))
}

func TestContains(t *testing.T) {
	processes := getProcesses(5)
	quorum := checkedNew(t, 3, processes...)

	assert.True(t, quorum.Contains(processes[0]))
	assert.True(t, quorum.Contains(processes[2]))
	assert.True(t, quorum.Contains(processes[4]))

	assert.False(t, quorum.Contains(&process.TestProcess{ManualID: 27}))
}

func TestContainsAny(t *testing.T) {
	processes := getProcesses(5)
	quorum := checkedNew(t, 3, processes...)

	assert.True(t, quorum.ContainsAny(processes[2], &process.TestProcess{ManualID: 42}))

	assert.False(t, quorum.ContainsAny(&process.TestProcess{ManualID: 15}, &process.TestProcess{ManualID: 42}))
}

func getProcesses(n int) []process.Process {
	out := make([]process.Process, n)

	for i := 0; i < n; i++ {
		out[i] = &process.TestProcess{ManualID: process.ID(i)}
	}

	return out
}
