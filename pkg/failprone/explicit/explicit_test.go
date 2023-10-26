package explicit

import (
	"encoding/binary"
	"hash/fnv"
	"testing"

	"github.com/stretchr/testify/assert"
	"gitlab.inf.unibe.ch/crypto/2023.asymmetric.consensus/asymmetric-quorums/pkg/process"
)

func TestNewSet(t *testing.T) {
	proc1 := &process.TestProcess{ManualID: 1}
	proc2 := &process.TestProcess{ManualID: 42}
	proc3 := &process.TestProcess{ManualID: 27}
	failProne1 := New(proc1, proc2)
	failProne2 := New(proc1, proc3)
	failProne3 := New(proc1, proc2, proc3)

	set := NewSet(failProne1, failProne2)

	assert.Equal(t, 2, set.Size())
	assert.True(t, set.Contains(failProne1))
	assert.True(t, set.Contains(failProne2))
	assert.False(t, set.Contains(failProne3))
}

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
	failProne := New(proc1)

	hashFn := fnv.New64()

	hashFn.Write([]byte{0x05})

	buf := make([]byte, 8)
	binary.LittleEndian.PutUint64(buf, process.SetHasher(*failProne.processes, fnv.New64()))
	hashFn.Write(buf)

	assert.Equal(t, hashFn.Sum64(), Hasher(failProne, fnv.New64()))
}

func TestNew(t *testing.T) {
	proc1 := &process.TestProcess{ManualID: 1}
	proc2 := &process.TestProcess{ManualID: 42}

	failProne := New(proc1, proc2)

	proc1Other := &process.TestProcess{ManualID: 1}
	proc2Other := &process.TestProcess{ManualID: 42}

	expectedProcesses := []process.Process{
		proc1Other,
		proc2Other,
	}

	assert.ElementsMatch(t, expectedProcesses, failProne.processes.Items())
}

func TestNewFromProcessSet(t *testing.T) {
	proc1 := &process.TestProcess{ManualID: 1}
	proc2 := &process.TestProcess{ManualID: 42}
	procSet := process.NewSet(proc1, proc2)

	failProne := NewFromProcessSet(*procSet)

	proc1Other := &process.TestProcess{ManualID: 1}
	proc2Other := &process.TestProcess{ManualID: 42}

	expectedProcesses := []process.Process{
		proc1Other,
		proc2Other,
	}

	assert.ElementsMatch(t, expectedProcesses, failProne.processes.Items())
}

func TestProcessSet(t *testing.T) {
	proc1 := &process.TestProcess{ManualID: 1}
	proc2 := &process.TestProcess{ManualID: 42}
	failProne := New(proc1, proc2)

	processSet := failProne.ProcessSet()

	assert.True(t, processSet.IsEqual(process.NewFrozenSet(proc1, proc2)))
}

func TestCanHandle(t *testing.T) {
	proc1, proc2, proc3, proc4 := process.TestProcess{ManualID: 1}, process.TestProcess{ManualID: 2}, process.TestProcess{ManualID: 3}, process.TestProcess{ManualID: 4}
	failProne := New(&proc1, &proc2, &proc3)

	// Subset of failprone set
	assert.True(t, failProne.CanHandle(process.NewFrozenSet(&proc1, &proc2)))

	// Equal to failprone set
	assert.True(t, failProne.CanHandle(process.NewFrozenSet(&proc1, &proc2, &proc3)))

	// Subset of quorum with added unrelated processes
	assert.False(t, failProne.CanHandle(process.NewFrozenSet(&proc1, &proc2, &proc4)))

	// Superset of quorum
	assert.False(t, failProne.CanHandle(process.NewFrozenSet(&proc1, &proc2, &proc3, &proc4)))
}

func TestExpand(t *testing.T) {
	p1, p2, p3 := process.TestProcess{ManualID: 1}, process.TestProcess{ManualID: 2}, process.TestProcess{ManualID: 3}
	failProne := New(&p1, &p2, &p3)

	set := failProne.Expand()
	assert.Equal(t, 1, set.Size())
	assert.ElementsMatch(t, []Explicit{failProne}, set.Items())
}

func TestString(t *testing.T) {
	proc1 := &process.TestProcess{ManualID: 1}
	proc2 := &process.TestProcess{ManualID: 42}
	proc3 := &process.TestProcess{ManualID: 17}
	proc4 := &process.TestProcess{ManualID: 100}

	failProne := New(proc1, proc2, proc3, proc4)
	assert.Equal(t, "Explicit{1, 17, 42, 100}", failProne.String())
}

func TestHash(t *testing.T) {
	proc1, proc2, proc3 := process.TestProcess{ManualID: 1}, process.TestProcess{ManualID: 2}, process.TestProcess{ManualID: 3}
	failProne := New(&proc1, &proc2, &proc3)

	assert.Equal(t, Hasher(failProne, fnv.New64()), failProne.Hash(fnv.New64()))
}

func TestEqual(t *testing.T) {
	p1 := &process.TestProcess{ManualID: 1}
	p2 := &process.TestProcess{ManualID: 2}
	p3 := &process.TestProcess{ManualID: 3}

	selector := New(p1, p2)

	// Empty
	{
		assert.True(t, New().Equal(New()), "Expected empty explicit selectors to be equal.")
	}

	// Equal
	{
		other := New(p1, p2)
		assert.True(t, selector.Equal(other), "Expected %s to be equal to %s", selector, other)
		assert.True(t, other.Equal(selector), "Expected %s to be equal to %s", other, selector)
	}

	// Missing item
	{
		other := New(p2)
		assert.False(t, selector.Equal(other), "Expected %s to not be equal to %s", selector, other)
		assert.False(t, other.Equal(selector), "Expected %s to not be equal to %s", other, selector)
	}

	// Disjoint
	{
		other := New(p3)
		assert.False(t, selector.Equal(other), "Expected %s to not be equal to %s", selector, other)
		assert.False(t, other.Equal(selector), "Expected %s to not be equal to %s", other, selector)
	}
}
