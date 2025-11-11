package b3checker

import (
	_ "embed"
	"testing"

	"github.com/stretchr/testify/assert"
	"gitlab.inf.unibe.ch/crypto/2023.asymmetric.consensus/asymmetric-quorums/pkg/failprone/explicit"
	"gitlab.inf.unibe.ch/crypto/2023.asymmetric.consensus/asymmetric-quorums/pkg/failprone/system"
	"gitlab.inf.unibe.ch/crypto/2023.asymmetric.consensus/asymmetric-quorums/pkg/failprone/threshold"
	"gitlab.inf.unibe.ch/crypto/2023.asymmetric.consensus/asymmetric-quorums/pkg/nested"
	"gitlab.inf.unibe.ch/crypto/2023.asymmetric.consensus/asymmetric-quorums/pkg/parser"
	"gitlab.inf.unibe.ch/crypto/2023.asymmetric.consensus/asymmetric-quorums/pkg/process"
	"gitlab.inf.unibe.ch/crypto/2023.asymmetric.consensus/asymmetric-quorums/pkg/testdata"
)

func newNested(t *testing.T, anyOf int, inner ...nested.Expandable) *nested.Nested {
	nested, err := nested.New(anyOf, inner...)
	assert.NoError(t, err)
	return nested
}

func newThreshold(t *testing.T, anyOf int, processes ...process.Process) *threshold.Threshold {
	thres, err := threshold.New(anyOf, processes...)
	assert.NoError(t, err)
	return &thres
}

func TestCheck(t *testing.T) {
	universe, asymmetricSystem := ct19Example1(t)
	result, _ := Check(universe, asymmetricSystem)
	assert.True(t, result)

	// Paper claims that it 'is easy to verify that B3(F_B) holds', but it doesn't actually hold. (:
	universe, asymmetricSystem = ct19Example2(t)
	result, _ = Check(universe, asymmetricSystem)
	assert.False(t, result)
}

func TestCheckWithTestVectors(t *testing.T) {
	systemDictionary, err := parser.ParseAsymmetricSystemDictionary("../../testdata/system-config.json")
	if !assert.NoError(t, err) {
		assert.FailNow(t, "Unable to load test data")
	}

	testVectors, err := testdata.Parse("../../testdata/test-vectors.json")
	if !assert.NoError(t, err) {
		assert.FailNow(t, "Unable to load test vectors")
	}

	for systemID, jsonSystem := range systemDictionary.Systems {
		testVector, ok := testVectors[systemID]
		if !ok {
			assert.FailNowf(t, "Unable to find test vector", "Unable to find test vector for system %s", systemID)
		}

		nativeSystem, _ := jsonSystem.ToNativeFailprone(nil)
		expandedSystem := make(system.ExplicitAsymmetric)
		for id, symmetricSystem := range nativeSystem {
			expandedSystem[id] = symmetricSystem.ToExplicit()
		}

		b3Result, _ := Check(testVector.NativeUniverse(), expandedSystem)

		assert.Equal(t, testVector.B3, b3Result, "Expected B3 results for system %s to match. Own result: %v, test vector: %v", systemID, b3Result, testVector.B3)
	}
}

func BenchmarkCheck(b *testing.B) {
	// We use one of Sabine Brunner's systems as a source of a 'reasonably complex' system.
	jsonSystem, err := parser.ParseAsymmetricSystem("benchmark.json")
	if !assert.NoError(b, err) {
		assert.FailNow(b, "Unable to load benchmark JSON")
	}

	// Expand system
	nativeSystem, _ := jsonSystem.ToNativeFailprone(nil)
	expandedSystem := make(system.ExplicitAsymmetric)
	universe := process.NewSet()
	for id, symmetricSystem := range nativeSystem {
		expandedSystem[id] = symmetricSystem.ToExplicit()
		// Populate universe while we're at it
		universe.Add(&process.TestProcess{ManualID: id})
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, _ = Check(*universe, expandedSystem)
	}
}

func processes(count int) []process.Process {
	processes := make([]process.Process, count)
	for i := 0; i < count; i++ {
		processes[i] = &process.TestProcess{ManualID: process.ID(i)}
	}

	return processes
}

func ct19Example1(t *testing.T) (process.Set, system.ExplicitAsymmetric) {
	p := processes(6)

	// F_A from CT19, p8
	f1 := newThreshold(t, 1, p[2], p[3], p[4], p[5]).Expand()
	f2 := newThreshold(t, 1, p[1], p[3], p[4], p[5]).Expand()
	f3 := newNested(t, 1, newThreshold(t, 1, p[1], p[2]), newThreshold(t, 1, p[4], p[5])).Expand()
	f4 := newThreshold(t, 1, p[1], p[2], p[3], p[5]).Expand()
	f5 := explicit.New(p[2], p[4])

	asymmetricSystem := system.ExplicitAsymmetric{
		process.ID(1): system.NewExplicitSymmetric(f1.Items()...),
		process.ID(2): system.NewExplicitSymmetric(f2.Items()...),
		process.ID(3): system.NewExplicitSymmetric(f3.Items()...),
		process.ID(4): system.NewExplicitSymmetric(f4.Items()...),
		process.ID(5): system.NewExplicitSymmetric(f5),
	}

	// Drop placeholder process
	universe := *process.NewFrozenSet(p[1:]...)

	return universe, asymmetricSystem
}

func ct19Example2(t *testing.T) (process.Set, system.ExplicitAsymmetric) {
	p := processes(7)

	// F_B from CT19, p14
	f1 := newNested(t, 2, newThreshold(t, 2, p[2], p[4], p[5]), explicit.New(p[6])).Expand()
	f2 := newNested(t, 2, newThreshold(t, 2, p[3], p[4], p[5]), explicit.New(p[6])).Expand()
	f3 := newNested(t, 2, newThreshold(t, 2, p[1], p[4], p[5]), explicit.New(p[6])).Expand()
	f4 := newNested(t, 2, newThreshold(t, 1, p[1], p[2], p[3], p[5]), explicit.New(p[6])).Expand()
	f5 := newNested(t, 2, newThreshold(t, 1, p[1], p[2], p[3], p[4]), explicit.New(p[6])).Expand()
	f6 := newNested(t, 2, newThreshold(t, 1, p[2], p[3], p[4], p[5]), explicit.New(p[1])).Expand()

	asymmetricSystem := system.ExplicitAsymmetric{
		process.ID(1): system.NewExplicitSymmetric(f1.Items()...),
		process.ID(2): system.NewExplicitSymmetric(f2.Items()...),
		process.ID(3): system.NewExplicitSymmetric(f3.Items()...),
		process.ID(4): system.NewExplicitSymmetric(f4.Items()...),
		process.ID(5): system.NewExplicitSymmetric(f5.Items()...),
		process.ID(6): system.NewExplicitSymmetric(f6.Items()...),
	}

	// Drop placeholder process
	universe := *process.NewFrozenSet(p[1:]...)
	universe.Freeze()

	return universe, asymmetricSystem
}
