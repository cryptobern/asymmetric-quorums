package guild

import (
	"encoding/binary"
	"hash/fnv"
	"testing"

	"github.com/stretchr/testify/assert"
	"gitlab.inf.unibe.ch/crypto/2023.asymmetric.consensus/asymmetric-quorums/pkg/failprone/explicit"
	"gitlab.inf.unibe.ch/crypto/2023.asymmetric.consensus/asymmetric-quorums/pkg/failprone/system"
	"gitlab.inf.unibe.ch/crypto/2023.asymmetric.consensus/asymmetric-quorums/pkg/failprone/threshold"
	"gitlab.inf.unibe.ch/crypto/2023.asymmetric.consensus/asymmetric-quorums/pkg/nested"
	"gitlab.inf.unibe.ch/crypto/2023.asymmetric.consensus/asymmetric-quorums/pkg/parser"
	"gitlab.inf.unibe.ch/crypto/2023.asymmetric.consensus/asymmetric-quorums/pkg/process"
	"gitlab.inf.unibe.ch/crypto/2023.asymmetric.consensus/asymmetric-quorums/pkg/set"
	"gitlab.inf.unibe.ch/crypto/2023.asymmetric.consensus/asymmetric-quorums/pkg/testdata"
)

func TestNewSet(t *testing.T) {
	guilds := []Guild{
		{*process.NewFrozenSet(&process.TestProcess{ManualID: process.ID(1)})},
		{*process.NewFrozenSet(&process.TestProcess{ManualID: process.ID(2)})},
	}
	set := NewSet(guilds...)

	assert.Equal(t, 2, set.Size())
	assert.True(t, set.Contains(Guild{*process.NewFrozenSet(&process.TestProcess{ManualID: process.ID(1)})}))
	assert.False(t, set.Contains(Guild{*process.NewFrozenSet(&process.TestProcess{ManualID: process.ID(42)})}))
}

func TestHasherInternals(t *testing.T) {
	guild := Guild{*process.NewFrozenSet(&process.TestProcess{ManualID: process.ID(1)})}

	hashFn := fnv.New64()
	hashFn.Write([]byte{0x07})

	processSetHash := process.SetHasher(guild.processes, fnv.New64())
	buf := make([]byte, 8)
	binary.LittleEndian.PutUint64(buf, processSetHash)
	hashFn.Write(buf)

	assert.Equal(t, hashFn.Sum64(), Hasher(guild, fnv.New64()))
}

func TestFind(t *testing.T) {
	// We'll test all possible subsets of faulty processes, albeit with
	// some heuristic to not have 2^7 test cases.. If F \subset P lead
	// to an empty guild then we won't bother testing F' \superset F,
	// that's bound to lead to an empty guild too.

	type TestCase = struct {
		faultyProcesses []process.ID
		guildProcesses  []process.ID
	}

	verify := func(testCases []TestCase, processes []process.Process, universe process.Set, failproneSystem system.ExplicitAsymmetric) {
		for _, testCase := range testCases {
			faulty := process.NewSet()
			for _, id := range testCase.faultyProcesses {
				faulty.Add(processes[id])
			}
			faulty.Freeze()

			expectedGuild := process.NewSet()
			for _, id := range testCase.guildProcesses {
				expectedGuild.Add(processes[id])
			}
			expectedGuild.Freeze()

			guild := Find(universe, *faulty, failproneSystem)

			assert.True(t, guild.processes.IsEqual(expectedGuild), "With faulty = %s expected guild = %s; Got guild = %s", faulty.String(), expectedGuild.String(), guild.processes.String())
		}

	}

	// Luca dataset
	processes, universe, failproneSystem := dataLuca()
	testCases := []TestCase{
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
	verify(testCases, processes, *universe, failproneSystem)

	// CT19 dataset
	processes, universe, failproneSystem = dataCT19()
	testCases = []TestCase{
		{faultyProcesses: []process.ID{}, guildProcesses: []process.ID{1, 2, 3, 4, 5}},
		{faultyProcesses: []process.ID{1}, guildProcesses: []process.ID{}},
		{faultyProcesses: []process.ID{2}, guildProcesses: []process.ID{1, 3, 4, 5}},
		{faultyProcesses: []process.ID{3}, guildProcesses: []process.ID{}},
		{faultyProcesses: []process.ID{4}, guildProcesses: []process.ID{1, 2, 3, 5}},
		{faultyProcesses: []process.ID{5}, guildProcesses: []process.ID{1, 2, 3, 4}},
		// All containing 1 are instant death => skipped
		{faultyProcesses: []process.ID{2, 4}, guildProcesses: []process.ID{}},
		{faultyProcesses: []process.ID{2, 5}, guildProcesses: []process.ID{}},
		// All containing 3 are instant death => skipped
		{faultyProcesses: []process.ID{4, 5}, guildProcesses: []process.ID{}},
	}
	verify(testCases, processes, *universe, failproneSystem)

}

func TestFindToleratedSystem(t *testing.T) {
	// Luca dataset
	p, universe, failproneSystem := dataLuca()

	system := FindToleratedSystem(*universe, failproneSystem)
	expected := set.NewGeneric[process.Set](
		process.SetHasher,
		*process.NewFrozenSet(),
		*process.NewFrozenSet(p[4], p[5], p[6], p[7]),
		*process.NewFrozenSet(p[4], p[6], p[7]),
		*process.NewFrozenSet(p[5], p[6], p[7]),
		*process.NewFrozenSet(p[6], p[7]),
		*process.NewFrozenSet(p[7]),
	)

	assert.True(t, expected.IsEqual(system), "Expected %s == %s", expected.String(), system.String())

	// CT19 dataset
	p, universe, failproneSystem = dataCT19()

	system = FindToleratedSystem(*universe, failproneSystem)
	expected = set.NewGeneric[process.Set](
		process.SetHasher,
		*process.NewFrozenSet(),
		*process.NewFrozenSet(p[2]),
		*process.NewFrozenSet(p[4]),
		*process.NewFrozenSet(p[5]),
	)

	assert.True(t, expected.IsEqual(system), "Expected %s == %s", expected.String(), system.String())
}

func TestFindToleratedSystemWithTestVectors(t *testing.T) {
	systemDictionary, err := parser.ParseAsymmetricSystemDictionary("../testdata/system-config.json")
	if !assert.NoError(t, err) {
		assert.FailNow(t, "Unable to load test data")
	}

	testVectors, err := testdata.Parse("../testdata/test-vectors.json")
	if !assert.NoError(t, err) {
		assert.FailNow(t, "Unable to load test vectors")
	}

	for systemID, jsonSystem := range systemDictionary.Systems {
		testVector, ok := testVectors[systemID]
		if !ok {
			assert.FailNowf(t, "Unable to find test vector", "Unable to find test vector for system %s", systemID)
			assert.FailNowf(t, "Unable to find test vector", "Unable to find test vector for system %s", systemID)
		}
		nativeSystem, _ := jsonSystem.ToNative(nil)
		expandedSystem := make(system.ExplicitAsymmetric)
		for id, symmetricSystem := range nativeSystem {
			expandedSystem[id] = symmetricSystem.ToExplicit()
		}

		ownToleratedSystem := FindToleratedSystem(testVector.NativeUniverse(), expandedSystem)
		testVectorToleratedSystem := testVector.NativeToleratedSystem()

		assert.True(t,
			ownToleratedSystem.IsEqual(&testVectorToleratedSystem),
			"Expected tolerated systems for system %s to match.\nOwn system: %s\nTest vector system: %s\nDiffering elements: %s", systemID, ownToleratedSystem, testVectorToleratedSystem, ownToleratedSystem.SymmetricDifference(&testVectorToleratedSystem),
		)
	}
}

func BenchmarkFindToleratedSystem(b *testing.B) {
	// We use one of Sabine Brunner's systems as a source of a 'reasonably complex' system.
	jsonSystem, err := parser.ParseAsymmetricSystem("benchmark.json")
	if !assert.NoError(b, err) {
		assert.FailNow(b, "Unable to load benchmark JSON")
	}

	// Expand system
	nativeSystem, _ := jsonSystem.ToNative(nil)
	expandedSystem := make(system.ExplicitAsymmetric)
	universe := process.NewSet()
	for id, symmetricSystem := range nativeSystem {
		expandedSystem[id] = symmetricSystem.ToExplicit()
		// Populate universe while we're at it
		universe.Add(&process.TestProcess{ManualID: id})
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = FindToleratedSystem(*universe, expandedSystem)
	}
}

// Test data based on sample system in Luca's paper, p15
func dataLuca() ([]process.Process, *process.Set, system.ExplicitAsymmetric) {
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

	failProneSystem := make(system.ExplicitAsymmetric)
	for processID, thresholdSystem := range thresholdFailproneSystem {
		flat := thresholdSystem.Expand()
		failProneSystem[processID] = system.NewExplicitSymmetric(flat.Items()...)
	}

	// Remove the placeholder P0 process
	universe := process.NewFrozenSet(p[1:]...)

	return p, universe, failProneSystem
}

// Test data based on sample system in CT19 paper, p8
func dataCT19() ([]process.Process, *process.Set, system.ExplicitAsymmetric) {
	// Sample system starts counting processes at 1. We inject a "fake" P0
	// so that p[i] in the slice corresponds to P_i in the paper. The placeholder
	// is then later thrown out.
	p := make([]process.Process, 6)
	for i := 0; i < len(p); i++ {
		p[i] = &process.TestProcess{ManualID: process.ID(i)}
	}

	thresholdFailproneSystem := map[process.ID]nested.Nested{
		process.ID(1): newNested(1,
			newThreshold(1, p[2], p[3], p[4], p[5]),
		),

		process.ID(2): newNested(1,
			newThreshold(1, p[1], p[3], p[4], p[5]),
		),

		process.ID(3): newNested(1,
			newThreshold(1, p[1], p[2]),
			newThreshold(1, p[4], p[5]),
		),

		process.ID(4): newNested(1,
			newThreshold(1, p[1], p[2], p[3], p[5]),
		),

		process.ID(5): newNested(2,
			explicit.New(p[2]),
			explicit.New(p[4]),
		),
	}

	failProneSystem := make(system.ExplicitAsymmetric)
	for processID, thresholdSystem := range thresholdFailproneSystem {
		flat := thresholdSystem.Expand()
		failProneSystem[processID] = system.NewExplicitSymmetric(flat.Items()...)
	}

	// Remove the placeholder P0 process
	universe := process.NewFrozenSet(p[1:]...)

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
