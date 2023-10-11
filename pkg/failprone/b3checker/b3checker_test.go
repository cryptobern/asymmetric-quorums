package b3checker

import (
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
	assert.True(t, Check(universe, asymmetricSystem))

	// Paper claims that it 'is easy to verify that B3(F_B) holds', but it doesn't actually hold. (:
	universe, asymmetricSystem = ct19Example2(t)
	assert.False(t, Check(universe, asymmetricSystem))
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

	for systemID, system := range systemDictionary.Systems {
		testVector, ok := testVectors[systemID]
		if !ok {
			assert.FailNowf(t, "Unable to find test vector for system %s", systemID)
		}

		_ = system
		_ = testVector
		// TODO implement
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
	universe := *process.NewSet(p[1:]...)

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
	universe := *process.NewSet(p[1:]...)

	return universe, asymmetricSystem
}

// func brunnerExample(t *testing.T) (process.Set, system.Asymmetric) {
// 	p := processes(7)
//
// 	// F_B from Sabine Brunner's thesis, p7
// 	f1 := newNested(t, 2, newThreshold(t, 2, p[2], p[4], p[5]), explicit.New(p[6])).Expand()
// 	f2 := newNested(t, 2, newThreshold(t, 2, p[3], p[4], p[5]), explicit.New(p[6])).Expand()
// 	f3 := newNested(t, 2, newThreshold(t, 2, p[1], p[4], p[5]), explicit.New(p[6])).Expand()
// 	f4 := newNested(t, 2, newThreshold(t, 1, p[1], p[2], p[3], p[5]), explicit.New(p[6])).Expand()
// 	f5 := newNested(t, 2, newThreshold(t, 1, p[1], p[2], p[3], p[4]), explicit.New(p[6])).Expand()
// 	f6 := newNested(t, 2, newThreshold(t, 1, p[2], p[3], p[4], p[5]), explicit.New(p[1])).Expand()
//
// 	asymmetricSystem := system.Asymmetric{
// 		process.ID(1): system.NewSymmetric(f1.Items()...),
// 		process.ID(2): system.NewSymmetric(f2.Items()...),
// 		process.ID(3): system.NewSymmetric(f3.Items()...),
// 		process.ID(4): system.NewSymmetric(f4.Items()...),
// 		process.ID(5): system.NewSymmetric(f5.Items()...),
// 		process.ID(6): system.NewSymmetric(f6.Items()...),
// 	}
//
// 	// Drop placeholder process
// 	universe := *process.NewSet(p[1:]...)
//
// 	return universe, asymmetricSystem
// }
