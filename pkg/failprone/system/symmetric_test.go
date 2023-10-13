package system

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"gitlab.inf.unibe.ch/crypto/2023.asymmetric.consensus/asymmetric-quorums/pkg/failprone"
	"gitlab.inf.unibe.ch/crypto/2023.asymmetric.consensus/asymmetric-quorums/pkg/failprone/explicit"
	"gitlab.inf.unibe.ch/crypto/2023.asymmetric.consensus/asymmetric-quorums/pkg/failprone/threshold"
	"gitlab.inf.unibe.ch/crypto/2023.asymmetric.consensus/asymmetric-quorums/pkg/process"
)

func TestGenericString(t *testing.T) {
	_, _, system := genericData()

	assert.Regexp(t, "^Symmetric\\{(Explicit.*|Threshold.*){2}\\}$", system.String())
}

func TestEqual(t *testing.T) {
	procs, failproneSets, sys := genericData()

	// Empty
	{
		a, b := NewSymmetric(), NewSymmetric()
		assert.True(t, a.Equal(&b), "Expected empty symmetric systems to be equal")
	}

	// Equal
	{
		other := NewSymmetric(failproneSets...)
		assert.True(t, sys.Equal(&other), "Expected %s to be equal to %s", sys, other)
		assert.True(t, other.Equal(&sys), "Expected %s to be equal to %s", other, sys)
	}

	// Different inner sets
	{
		other := NewSymmetric(explicit.New(procs[0], procs[1]))
		assert.False(t, sys.Equal(&other), "Expected %s to not be equal to %s", sys, other)
		assert.False(t, other.Equal(&sys), "Expected %s to not be equal to %s", other, sys)
	}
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
