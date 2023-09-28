package threshold

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"gitlab.inf.unibe.ch/crypto/2023.asymmetric.consensus/asymmetric-quorums/pkg/process"
	"gitlab.inf.unibe.ch/crypto/2023.asymmetric.consensus/asymmetric-quorums/pkg/quorum"
	"gitlab.inf.unibe.ch/crypto/2023.asymmetric.consensus/asymmetric-quorums/pkg/set"
)

func TestImplementsQuorumInterface(t *testing.T) {
	assert.Implements(t, (*quorum.Quorum)(nil), new(Threshold))
}

func TestIsFulfilled(t *testing.T) {
	processes := getProcesses(5)
	quorum := New(3, processes...)

	// Less than 3
	subset := set.New(process.Hasher, processes[0], processes[3])
	assert.False(t, quorum.IsFulfilled(subset))

	// Exactly 3
	subset = set.New(process.Hasher, processes[0], processes[2], processes[3])
	assert.True(t, quorum.IsFulfilled(subset))

	// More than 3
	subset = set.New(process.Hasher, processes...)
	assert.True(t, quorum.IsFulfilled(subset))
}

func TestContains(t *testing.T) {
	processes := getProcesses(5)
	quorum := New(3, processes...)

	assert.True(t, quorum.Contains(processes[0]))
	assert.True(t, quorum.Contains(processes[2]))
	assert.True(t, quorum.Contains(processes[4]))

	assert.False(t, quorum.Contains(&process.TestProcess{ManualID: 27}))
}

func TestContainsAny(t *testing.T) {
	processes := getProcesses(5)
	quorum := New(3, processes...)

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
