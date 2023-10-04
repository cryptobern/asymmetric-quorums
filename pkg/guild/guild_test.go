package guild

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"gitlab.inf.unibe.ch/crypto/2023.asymmetric.consensus/asymmetric-quorums/pkg/failprone/explicit"
	"gitlab.inf.unibe.ch/crypto/2023.asymmetric.consensus/asymmetric-quorums/pkg/failprone/system"
	"gitlab.inf.unibe.ch/crypto/2023.asymmetric.consensus/asymmetric-quorums/pkg/failprone/threshold"
	"gitlab.inf.unibe.ch/crypto/2023.asymmetric.consensus/asymmetric-quorums/pkg/nested"
	"gitlab.inf.unibe.ch/crypto/2023.asymmetric.consensus/asymmetric-quorums/pkg/process"
	"gitlab.inf.unibe.ch/crypto/2023.asymmetric.consensus/asymmetric-quorums/pkg/set"
)

func TestFind(t *testing.T) {
	processes, universe, failproneSystem := data()

	// We'll test all possible subsets of faulty processes, albeit with
	// some heuristic to not have 2^7 test cases.. If F \subset P lead
	// to an empty guild then we won't bother testing F' \superset F,
	// that's bound to lead to an empty guild too.

	testCases := []struct {
		faultyProcesses []process.ID
		guildProcesses  []process.ID
	}{
		{faultyProcesses: []process.ID{}, guildProcesses: []process.ID{1, 2, 3, 4, 5, 6, 7}},

		{faultyProcesses: []process.ID{1}, guildProcesses: []process.ID{}},
		{faultyProcesses: []process.ID{2}, guildProcesses: []process.ID{}},
		{faultyProcesses: []process.ID{3}, guildProcesses: []process.ID{}},
		{faultyProcesses: []process.ID{4}, guildProcesses: []process.ID{1, 2, 3, 5}},
		{faultyProcesses: []process.ID{5}, guildProcesses: []process.ID{1, 2, 3, 4}},
		{faultyProcesses: []process.ID{6}, guildProcesses: []process.ID{1, 2, 3, 4, 5}},
		{faultyProcesses: []process.ID{7}, guildProcesses: []process.ID{1, 2, 3, 4, 5, 6}},

		// => Needn't check any more subsets containing 1, 2 or 3

		{faultyProcesses: []process.ID{4, 5}, guildProcesses: []process.ID{1, 2, 3}},
		{faultyProcesses: []process.ID{4, 6}, guildProcesses: []process.ID{1, 2, 3, 5}},
		{faultyProcesses: []process.ID{4, 7}, guildProcesses: []process.ID{1, 2, 3, 5}},
		{faultyProcesses: []process.ID{5, 6}, guildProcesses: []process.ID{1, 2, 3, 4}},
		{faultyProcesses: []process.ID{5, 7}, guildProcesses: []process.ID{1, 2, 3, 4}},
		{faultyProcesses: []process.ID{6, 7}, guildProcesses: []process.ID{1, 2, 3, 4, 5}},

		{faultyProcesses: []process.ID{4, 5, 6}, guildProcesses: []process.ID{1, 2, 3}},
		{faultyProcesses: []process.ID{4, 5, 7}, guildProcesses: []process.ID{1, 2, 3}},
		{faultyProcesses: []process.ID{4, 6, 7}, guildProcesses: []process.ID{1, 2, 3, 5}},
		{faultyProcesses: []process.ID{5, 6, 7}, guildProcesses: []process.ID{1, 2, 3, 4}},

		{faultyProcesses: []process.ID{4, 5, 6, 7}, guildProcesses: []process.ID{1, 2, 3}},
	}

	for _, testCase := range testCases {
		faulty := process.NewSet()
		for _, id := range testCase.faultyProcesses {
			faulty.Add(processes[id])
		}

		expectedGuild := process.NewSet()
		for _, id := range testCase.guildProcesses {
			expectedGuild.Add(processes[id])
		}

		guild := Find(*universe, *faulty, failproneSystem)

		assert.True(t, guild.processes.IsEqual(expectedGuild), "With faulty = %s expected guild = %s; Got guild = %s", faulty.String(), expectedGuild.String(), guild.processes.String())
	}

}

func TestFindToleratedSystem(t *testing.T) {
	p, universe, failproneSystem := data()

	system := FindToleratedSystem(*universe, failproneSystem)
	expected := set.New[process.Set](
		set.Hasher[process.Process],
		*process.NewSet(),
		*process.NewSet(p[4], p[5], p[6], p[7]),
		*process.NewSet(p[4], p[6], p[7]),
		*process.NewSet(p[5], p[6], p[7]),
		*process.NewSet(p[6], p[7]),
		*process.NewSet(p[7]),
	)

	assert.True(t, expected.IsEqual(system), "Expected %s == %s", expected.String(), system.String())
}

// Test data based on sample system in Luca's paper, p15
func data() ([]process.Process, *process.Set, system.Asymmetric) {
	// Sample system starts counting processes at 1. We inject a "fake" P0
	// so that p[i] in the slice corresponds to P_i in the paper. The placeholder
	// is then later thrown out.
	p := make([]process.Process, 8)
	for i := 0; i < len(p); i++ {
		p[i] = &process.TestProcess{ManualID: process.ID(i)}
	}

	thresholdFailproneSystem := map[process.ID]nested.Nested{
		process.ID(1): newNested(3,
			newThreshold(2, p[2], p[4], p[5]),
			explicit.New(p[6]),
			explicit.New(p[7]),
		),

		process.ID(2): newNested(3,
			newThreshold(2, p[3], p[4], p[5]),
			explicit.New(p[6]),
			explicit.New(p[7]),
		),

		process.ID(3): newNested(3,
			newThreshold(2, p[1], p[4], p[5]),
			explicit.New(p[6]),
			explicit.New(p[7]),
		),

		process.ID(4): newNested(3,
			newThreshold(1, p[1], p[2], p[3], p[5]),
			explicit.New(p[6]),
			explicit.New(p[7]),
		),

		process.ID(5): newNested(3,
			newThreshold(1, p[1], p[2], p[3], p[4]),
			explicit.New(p[6]),
			explicit.New(p[7]),
		),

		process.ID(6): newNested(3,
			explicit.New(p[1]),
			explicit.New(p[3]),
			explicit.New(p[7]),
		),

		process.ID(7): newNested(1,
			newThreshold(3, p[3], p[4], p[5]),
		),
	}

	failProneSystem := make(system.Asymmetric)
	for processID, thresholdSystem := range thresholdFailproneSystem {
		flat := thresholdSystem.Expand()
		failProneSystem[processID] = system.NewSymmetric(flat.Items()...)
	}

	// Remove the placeholder P0 process
	universe := process.NewSet(p[1:]...)

	return p, universe, failProneSystem
}

func newThreshold(anyOf int, processes ...process.Process) threshold.Threshold {
	failProne, err := threshold.New(anyOf, processes...)
	if err != nil {
		panic(err)
	}

	return failProne
}

func newNested(anyOf int, inner ...nested.Expandable) nested.Nested {
	nested, err := nested.New(anyOf, inner...)
	if err != nil {
		panic(err)
	}

	return *nested
}
