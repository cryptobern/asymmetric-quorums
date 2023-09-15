package explicit

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"gitlab.inf.unibe.ch/crypto/2023.asymmetric.consensus/asymmetric-quorums/pkg/process"
)

func TestNew(t *testing.T) {
	proc1 := process.TestProcess{ManualID: 1}
	proc2 := process.TestProcess{ManualID: 42}

	quo := New([]process.Process{&proc1, &proc2})

	p, ok := quo.processes[proc1.ManualID].(*process.TestProcess)
	assert.True(t, ok && *p == proc1, "Expected process at index %d to be %+v of type TestProcess, was %+v", proc1.ManualID, proc1, p)

	p, ok = quo.processes[proc2.ManualID].(*process.TestProcess)
	assert.True(t, ok && *p == proc2, "Expected process at index %d to be %+v of type TestProcess, was %+v", proc2.ManualID, proc2, p)
}

func TestIsFulfilled(t *testing.T) {
	proc1, proc2, proc3, proc4 := process.TestProcess{ManualID: 1}, process.TestProcess{ManualID: 2}, process.TestProcess{ManualID: 3}, process.TestProcess{ManualID: 4}
	quo := New([]process.Process{&proc1, &proc2, &proc3})

	// Subset of quorum
	assert.False(t, quo.IsFulfilled([]process.Process{&proc1, &proc2}))

	// Subset of quorum with added unrelated processes
	assert.False(t, quo.IsFulfilled([]process.Process{&proc1, &proc2, &proc4}))

	// Equal to quorum
	assert.True(t, quo.IsFulfilled([]process.Process{&proc1, &proc2, &proc3}))

	// Superset of quorum
	assert.True(t, quo.IsFulfilled([]process.Process{&proc1, &proc2, &proc3, &proc4}))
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

	assert.False(t, quo.ContainsAny([]process.Process{&proc3, &proc4}))

	assert.True(t, quo.ContainsAny([]process.Process{&proc1, &proc3, &proc4}))

	assert.True(t, quo.ContainsAny([]process.Process{&proc1, &proc2, &proc4}))
}
