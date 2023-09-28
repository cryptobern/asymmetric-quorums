package explicit

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"gitlab.inf.unibe.ch/crypto/2023.asymmetric.consensus/asymmetric-quorums/pkg/process"
	"gitlab.inf.unibe.ch/crypto/2023.asymmetric.consensus/asymmetric-quorums/pkg/quorum"
	"gitlab.inf.unibe.ch/crypto/2023.asymmetric.consensus/asymmetric-quorums/pkg/set"
)

func TestNew(t *testing.T) {
	proc1 := &process.TestProcess{ManualID: 1}
	proc2 := &process.TestProcess{ManualID: 42}

	quo := New([]process.Process{proc1, proc2})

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
	quo := New([]process.Process{&proc1, &proc2, &proc3})

	// Subset of quorum
	assert.False(t, quo.IsFulfilled(set.New[process.Process](process.Hasher, &proc1, &proc2)))

	// Subset of quorum with added unrelated processes
	assert.False(t, quo.IsFulfilled(set.New[process.Process](process.Hasher, &proc1, &proc2, &proc4)))

	// Equal to quorum
	assert.True(t, quo.IsFulfilled(set.New[process.Process](process.Hasher, &proc1, &proc2, &proc3)))

	// Superset of quorum
	assert.True(t, quo.IsFulfilled(set.New[process.Process](process.Hasher, &proc1, &proc2, &proc3, &proc4)))
}

func TestContains(t *testing.T) {
	proc1, proc2, proc3, proc4 := process.TestProcess{ManualID: 1}, process.TestProcess{ManualID: 2}, process.TestProcess{ManualID: 3}, process.TestProcess{ManualID: 4}
	quo := New([]process.Process{&proc1, &proc2, &proc3})

	for _, proc := range []process.Process{&proc1, &proc2, &proc3} {
		assert.True(t, quo.Contains(proc))
	}

	assert.False(t, quo.Contains(&proc4))
}

func TestContainsAny(t *testing.T) {
	proc1, proc2, proc3, proc4 := process.TestProcess{ManualID: 1}, process.TestProcess{ManualID: 2}, process.TestProcess{ManualID: 3}, process.TestProcess{ManualID: 4}
	quo := New([]process.Process{&proc1, &proc2})

	assert.False(t, quo.ContainsAny(&proc3, &proc4))

	assert.True(t, quo.ContainsAny(&proc1, &proc3, &proc4))

	assert.True(t, quo.ContainsAny(&proc1, &proc2, &proc4))
}
