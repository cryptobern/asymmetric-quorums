package quorum

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"gitlab.inf.unibe.ch/crypto/2023.asymmetric.consensus/asymmetric-quorums/pkg/process"
	"gitlab.inf.unibe.ch/crypto/2023.asymmetric.consensus/asymmetric-quorums/pkg/quorum/explicit"
	"gitlab.inf.unibe.ch/crypto/2023.asymmetric.consensus/asymmetric-quorums/pkg/set"
)

func TestIsQuorum(t *testing.T) {
	system, quorums, processes := data()

	// q0, q1, q3, q4 do not form a quorum
	candidate := set.New(process.Hasher, processes[0], processes[1], processes[3], processes[4])
	_, ok := system.IsQuorum(candidate)
	assert.False(t, ok)

	// q3, q4, q5 do form a quorum
	candidate = set.New(process.Hasher, processes[3], processes[4], processes[5])
	quorum, ok := system.IsQuorum(candidate)
	assert.True(t, ok)
	assert.Equal(t, quorums[1], *quorum)

	// q0, q1, q2, q3, q4 do a quorum
	candidate = set.New(process.Hasher, processes[0], processes[1], processes[2], processes[3], processes[4])
	quorum, ok = system.IsQuorum(candidate)
	assert.True(t, ok)
	assert.Equal(t, quorums[0], *quorum)
}

func TestIsKernel(t *testing.T) {
	system, _, processes := data()

	// q0, q3, q6 do form a kernel
	candidate := set.New(process.Hasher, processes[0], processes[3], processes[6])
	assert.True(t, system.IsKernel(candidate))

	// q0, q1, q2, q3, q6 do form a kernel
	candidate = set.New(process.Hasher, processes[0], processes[1], processes[2], processes[3], processes[6])
	assert.True(t, system.IsKernel(candidate))

	// q0, q1, q2, q3 do not form a kernel
	candidate = set.New(process.Hasher, processes[0], processes[1], processes[2], processes[3])
	assert.False(t, system.IsKernel(candidate))
}
func data() (System, []Quorum, []process.Process) {
	processes := make([]process.Process, 0)
	for i := process.ID(0); i < 10; i++ {
		processes = append(processes, &process.TestProcess{ManualID: i})
	}

	q1 := explicit.New(processes[0:3])
	q2 := explicit.New(processes[3:6])
	q3 := explicit.New(processes[6:])
	quorums := []Quorum{&q1, &q2, &q3}

	system := System{Quorums: quorums}

	return system, quorums, processes
}
