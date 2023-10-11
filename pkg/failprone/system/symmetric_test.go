package system

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"gitlab.inf.unibe.ch/crypto/2023.asymmetric.consensus/asymmetric-quorums/pkg/failprone"
	"gitlab.inf.unibe.ch/crypto/2023.asymmetric.consensus/asymmetric-quorums/pkg/failprone/explicit"
	"gitlab.inf.unibe.ch/crypto/2023.asymmetric.consensus/asymmetric-quorums/pkg/failprone/threshold"
	"gitlab.inf.unibe.ch/crypto/2023.asymmetric.consensus/asymmetric-quorums/pkg/process"
)

func TestGenericCanHandle(t *testing.T) {
	processes, failproneSets, failproneSystem := genericData()
	_ = failproneSets

	// Subset of failproneSets[0]
	failed := process.NewSet(processes[0], processes[2])
	assert.True(t, failproneSystem.CanHandle(failed), "System should be able to handle failure of {P0, P2}")

	// Subset of failproneSets[1]
	failed = process.NewSet(processes[4], processes[5])
	assert.True(t, failproneSystem.CanHandle(failed), "System should be able to handle failure of {P3, P4, P5}")

	// Equal to failproneSets[1]
	failed = process.NewSet(processes[3], processes[4], processes[5])
	assert.False(t, failproneSystem.CanHandle(failed), "System should be able to handle failure of {P3, P4, P5}")

	// Combination of failproneSets[0] and failproneSets[1]
	failed = process.NewSet(processes[0], processes[2], processes[3])
	assert.False(t, failproneSystem.CanHandle(failed), "System should not be able to handle failure of {P0, P6}")
	// Contains process not in any failprone set
	failed = process.NewSet(processes[0], processes[6])
	assert.False(t, failproneSystem.CanHandle(failed), "System should not be able to handle failure of {P0, P6}")
}

func TestGenericString(t *testing.T) {
	_, _, system := explicitData()

	assert.Regexp(t, "^ExplicitSymmetric\\{Explicit.*Explicit.*\\}$", system.String())
}

func genericData() ([]process.Process, []failprone.Failprone, Symmetric) {
	procs := []process.Process{
		&process.TestProcess{ManualID: 0},
		&process.TestProcess{ManualID: 1},
		&process.TestProcess{ManualID: 2},
		&process.TestProcess{ManualID: 3},
		&process.TestProcess{ManualID: 4},
		&process.TestProcess{ManualID: 5},
		&process.TestProcess{ManualID: 6},
	}

	threshold, err := threshold.New(2, procs[3], procs[4], procs[5])
	if err != nil {
		panic(err)
	}
	sets := []failprone.Failprone{
		explicit.New(procs[0], procs[1], procs[2]),
		threshold,
	}

	system := NewSymmetric(sets...)

	return procs, sets, system
}
