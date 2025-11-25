package quorum

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"gitlab.inf.unibe.ch/crypto/2023.asymmetric.consensus/asymmetric-quorums/pkg/process"
	"gitlab.inf.unibe.ch/crypto/2023.asymmetric.consensus/asymmetric-quorums/pkg/selector"
)

func TestIsQuorum(t *testing.T) {
	{
		system, _, processes := exampleSystemExplicit()

		// (0, 1, 3, 4) do not form a quorum
		candidate := *process.NewFrozenSet(processes[0], processes[1], processes[3], processes[4])
		_, ok := system.IsQuorum(candidate)
		assert.False(t, ok)

		// (3, 4, 5) do form a quorum
		candidate = *process.NewFrozenSet(processes[3], processes[4], processes[5])
		_, ok = system.IsQuorum(candidate)
		assert.True(t, ok)

		// (0, 1, 2, 3, 4) do form a quorum
		candidate = *process.NewFrozenSet(processes[0], processes[1], processes[2], processes[3], processes[4])
		_, ok = system.IsQuorum(candidate)
		assert.True(t, ok)
	}

	{
		system, _, processes := exampleSystemNested()

		// System is effectively:
		// One-Of(
		//   One-Of( Two-Of( 0, 1, 2 ), Two-Of( 3, 4, 5 ) ),
		//   Three-Of( 6, 7, 8, 9 )
		// )

		// (1, 6, 8, 9) is a quorum.
		candidate := *process.NewFrozenSet(processes[0], processes[6], processes[8], processes[9])
		_, ok := system.IsQuorum(candidate)
		assert.True(t, ok)

		// (1, 8, 9) is not a quorum.
		candidate = *process.NewFrozenSet(processes[0], processes[8], processes[9])
		_, ok = system.IsQuorum(candidate)
		assert.False(t, ok)

		// (0, 1, 6, 8) is a quorum.
		candidate = *process.NewFrozenSet(processes[0], processes[1], processes[6], processes[8])
		_, ok = system.IsQuorum(candidate)
		assert.True(t, ok)

		// (0, 6, 8) is not a quorum.
		candidate = *process.NewFrozenSet(processes[0], processes[6], processes[8])
		_, ok = system.IsQuorum(candidate)
		assert.False(t, ok)

		// (0, 1, 6, 8, 9) is a quorum.
		candidate = *process.NewFrozenSet(processes[0], processes[1], processes[6], processes[8], processes[9])
		_, ok = system.IsQuorum(candidate)
		assert.True(t, ok)
	}
}

func TestSystemIsKernel(t *testing.T) {
	{
		system, _, processes := exampleSystemExplicit()

		// (0, 4, 9) is a (minimal) kernel
		candidate := *process.NewFrozenSet(processes[0], processes[4], processes[9])
		assert.True(t, system.IsKernel(candidate))

		// (0, 1, 4, 8, 9) is a (non-minimal) kernel
		candidate = *process.NewFrozenSet(processes[0], processes[1], processes[4], processes[8], processes[9])
		assert.True(t, system.IsKernel(candidate))

		// (0, 4) is not
		candidate = *process.NewFrozenSet(processes[0], processes[4])
		assert.False(t, system.IsKernel(candidate))
	}
	{
		system, _, processes := exampleSystemNested()
		// This sytem contains two selectors, namely
		// {
		//   1-out-of-{
		//     2-out-of-{ p0, p1, p2 },
		//     2-out-of-{ p3, p4, p5 },
		//   },
		//   3-out-of-{ p6, p7, p8, p9 },
		// }

		// (0, 2, 3, 4, 7, 8) is a (minimal) kernel
		candidate := *process.NewFrozenSet(processes[0], processes[2], processes[3], processes[4], processes[7], processes[8])
		assert.True(t, system.IsKernel(candidate))

		// (0, 3, 4, 7, 8) is not a kernel
		candidate = *process.NewFrozenSet(processes[0], processes[3], processes[4], processes[7], processes[8])
		assert.False(t, system.IsKernel(candidate))

		// (0, 2, 3, 4, 7) is not a kernel
		candidate = *process.NewFrozenSet(processes[0], processes[2], processes[3], processes[4], processes[7])
		assert.False(t, system.IsKernel(candidate))

		// (0, 2, 3, 5, 7, 8, 9) is a (non-minimal) kernel
		candidate = *process.NewFrozenSet(processes[0], processes[2], processes[3], processes[5], processes[7], processes[8], processes[9])
		assert.True(t, system.IsKernel(candidate))

		// (0, 3, 7, 8, 9) is not a kernel
		candidate = *process.NewFrozenSet(processes[0], processes[3], processes[7], processes[8], processes[9])
		assert.False(t, system.IsKernel(candidate))
	}
}

func exampleSystemExplicit() (System, selector.Set, []process.Process) {
	// The returned system is of the form:
	// {
	//   { p0, p1, p2 },
	//   { p3, p4, p5 },
	//   { p6, p7, p8, p9 },
	// }
	processes := make([]process.Process, 0)
	for i := range process.ID(10) {
		processes = append(processes, &process.TestProcess{ManualID: i})
	}

	q1 := selector.NewExplicit(processes[0:3]...)
	q2 := selector.NewExplicit(processes[3:6]...)
	q3 := selector.NewExplicit(processes[6:]...)
	quorums := selector.NewSet(&q1, &q2, &q3)

	system := System{Quorums: quorums}
	return system, quorums, processes
}

func exampleSystemNested() (System, selector.Set, []process.Process) {
	// The returned system is of the form:
	// {
	//   1-out-of-{
	//     2-out-of-{ p0, p1, p2 },
	//     2-out-of-{ p3, p4, p5 },
	//   },
	//   3-out-of-{ p6, p7, p8, p9 },
	// }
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

	quorums := selector.NewSet(&q1, &q2)

	system := System{Quorums: quorums}
	return system, quorums, processes
}
