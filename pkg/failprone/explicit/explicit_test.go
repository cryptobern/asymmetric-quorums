package explicit

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"gitlab.inf.unibe.ch/crypto/2023.asymmetric.consensus/asymmetric-quorums/pkg/failprone"
	"gitlab.inf.unibe.ch/crypto/2023.asymmetric.consensus/asymmetric-quorums/pkg/process"
	"gitlab.inf.unibe.ch/crypto/2023.asymmetric.consensus/asymmetric-quorums/pkg/set"
)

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

func TestImplementsFailproneInterface(t *testing.T) {
	assert.Implements(t, (*failprone.Failprone)(nil), new(Explicit))
}

func TestCanHandle(t *testing.T) {
	proc1, proc2, proc3, proc4 := process.TestProcess{ManualID: 1}, process.TestProcess{ManualID: 2}, process.TestProcess{ManualID: 3}, process.TestProcess{ManualID: 4}
	failProne := New(&proc1, &proc2, &proc3)

	// Subset of failprone set
	assert.True(t, failProne.CanHandle(set.New[process.Process](&proc1, &proc2)))

	// Equal to failprone set
	assert.True(t, failProne.CanHandle(set.New[process.Process](&proc1, &proc2, &proc3)))

	// Subset of quorum with added unrelated processes
	assert.False(t, failProne.CanHandle(set.New[process.Process](&proc1, &proc2, &proc4)))

	// Superset of quorum
	assert.False(t, failProne.CanHandle(set.New[process.Process](&proc1, &proc2, &proc3, &proc4)))
}

func TestString(t *testing.T) {
	proc1 := &process.TestProcess{ManualID: 1}
	proc2 := &process.TestProcess{ManualID: 42}
	proc3 := &process.TestProcess{ManualID: 17}
	proc4 := &process.TestProcess{ManualID: 100}

	failProne := New(proc1, proc2, proc3, proc4)
	assert.Equal(t, "All of: {1, 17, 42, 100}", failProne.String())
}
