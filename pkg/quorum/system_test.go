package quorum

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"gitlab.inf.unibe.ch/crypto/2023.asymmetric.consensus/asymmetric-quorums/pkg/process"
	"gitlab.inf.unibe.ch/crypto/2023.asymmetric.consensus/asymmetric-quorums/pkg/selector"
)

func TestIsQuorum(t *testing.T) {
	{
		system, selectors, processes := exampleSystemExplicit()

		// (0, 1, 3, 4) do not form a quorum
		candidate := process.NewFrozenSet(processes[0], processes[1], processes[3], processes[4])
		_, ok := system.IsQuorum(candidate)
		assert.False(t, ok)

		// (3, 4, 5) do form a quorum
		candidate = process.NewFrozenSet(processes[3], processes[4], processes[5])
		quorum, ok := system.IsQuorum(candidate)
		assert.True(t, ok)
		assert.Equal(t, selectors[1], *quorum)

		// (0, 1, 2, 3, 4) do form a quorum
		candidate = process.NewFrozenSet(processes[0], processes[1], processes[2], processes[3], processes[4])
		quorum, ok = system.IsQuorum(candidate)
		assert.True(t, ok)
		assert.Equal(t, selectors[0], *quorum)
	}

	{
		system, selectors, processes := exampleSystemNested()

		// System is effectively:
		// One-Of(
		//   One-Of( Two-Of( 0, 1, 2 ), Two-Of( 3, 4, 5 ) ),
		//   Three-Of( 6, 7, 8, 9 )
		// )

		// (1, 6, 8, 9) is a quorum.
		candidate := process.NewFrozenSet(processes[0], processes[6], processes[8], processes[9])
		quorum, ok := system.IsQuorum(candidate)
		assert.True(t, ok)
		assert.Equal(t, selectors[1], *quorum)

		// (1, 8, 9) is not a quorum.
		candidate = process.NewFrozenSet(processes[0], processes[8], processes[9])
		_, ok = system.IsQuorum(candidate)
		assert.False(t, ok)
		assert.Equal(t, selectors[1], *quorum)

		// (0, 1, 6, 8) is a quorum.
		candidate = process.NewFrozenSet(processes[0], processes[1], processes[6], processes[8])
		quorum, ok = system.IsQuorum(candidate)
		assert.True(t, ok)
		assert.Equal(t, selectors[0], *quorum)

		// (0, 6, 8) is not a quorum.
		candidate = process.NewFrozenSet(processes[0], processes[6], processes[8])
		_, ok = system.IsQuorum(candidate)
		assert.False(t, ok)
		assert.Equal(t, selectors[0], *quorum)

		// (0, 1, 6, 8, 9) is a quorum.
		candidate = process.NewFrozenSet(processes[0], processes[1], processes[6], processes[8], processes[9])
		_, ok = system.IsQuorum(candidate)
		assert.True(t, ok)
	}
}

func exampleSystemExplicit() (System, []selector.Selector, []process.Process) {
	processes := make([]process.Process, 0)
	for i := range process.ID(10) {
		processes = append(processes, &process.TestProcess{ManualID: i})
	}

	q1 := selector.NewExplicit(processes[0:3]...)
	q2 := selector.NewExplicit(processes[3:6]...)
	q3 := selector.NewExplicit(processes[6:]...)
	quorums := []selector.Selector{&q1, &q2, &q3}

	system := System{Quorums: quorums}
	return system, quorums, processes
}

func exampleSystemNested() (System, []selector.Selector, []process.Process) {
	processes := make([]process.Process, 0)
	for i := range process.ID(10) {
		processes = append(processes, &process.TestProcess{ManualID: i})
	}

	lower1a, err := selector.NewThreshold(2, processes[0:3]...)
	if err != nil {
		panic(err)
	}
	lower1b, err := selector.NewThreshold(2, processes[3:6]...)
	if err != nil {
		panic(err)
	}
	q1, err := selector.NewNested(1, &lower1a, &lower1b)
	if err != nil {
		panic(err)
	}

	q2, err := selector.NewThreshold(3, processes[6:]...)
	if err != nil {
		panic(err)
	}

	quorums := []selector.Selector{&q1, &q2}

	system := System{Quorums: quorums}
	return system, quorums, processes
}
