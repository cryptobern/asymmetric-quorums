package system

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"gitlab.inf.unibe.ch/crypto/2023.asymmetric.consensus/asymmetric-quorums/pkg/process"
	"gitlab.inf.unibe.ch/crypto/2023.asymmetric.consensus/asymmetric-quorums/pkg/selector"
)

func TestExplicitCanHandle(t *testing.T) {
	processes, failproneSets, failproneSystem := explicitData()
	_ = failproneSets

	// Subset of failproneSets[0]
	failed := process.NewFrozenSet(processes[0], processes[2])
	assert.True(t, failproneSystem.CanHandle(failed), "System should be able to handle failure of {P0, P2}")

	// Equal to failproneSets[1]
	failed = process.NewFrozenSet(processes[3], processes[4], processes[5])
	assert.True(t, failproneSystem.CanHandle(failed), "System should be able to handle failure of {P3, P4, P5}")

	// Combination of failproneSets[0] and failproneSets[1]
	failed = process.NewFrozenSet(processes[0], processes[2], processes[3])
	assert.False(t, failproneSystem.CanHandle(failed), "System should not be able to handle failure of {P0, P6}")
	// Contains process not in any failprone set
	failed = process.NewFrozenSet(processes[0], processes[6])
	assert.False(t, failproneSystem.CanHandle(failed), "System should not be able to handle failure of {P0, P6}")
}

func TestExplicitString(t *testing.T) {
	_, _, system := explicitData()

	assert.Regexp(t, "^ExplicitSymmetric\\{Explicit.*Explicit.*\\}$", system.String())
}

func explicitData() ([]process.Process, []selector.Explicit, ExplicitSymmetric) {
	procs := []process.Process{
		&process.TestProcess{ManualID: 0},
		&process.TestProcess{ManualID: 1},
		&process.TestProcess{ManualID: 2},
		&process.TestProcess{ManualID: 3},
		&process.TestProcess{ManualID: 4},
		&process.TestProcess{ManualID: 5},
		&process.TestProcess{ManualID: 6},
	}

	sets := []selector.Explicit{
		selector.NewExplicit(procs[0], procs[1], procs[2]),
		selector.NewExplicit(procs[3], procs[4], procs[5]),
	}

	system := NewExplicitSymmetric(sets...)

	return procs, sets, system
}
