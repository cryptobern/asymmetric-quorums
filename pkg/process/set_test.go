package process

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"gitlab.inf.unibe.ch/crypto/2023.asymmetric.consensus/asymmetric-quorums/pkg/set"
)

func TestNewSet(t *testing.T) {
	procs := []Process{
		&TestProcess{ManualID: 10},
		&TestProcess{ManualID: 15},
	}
	set := NewSet(procs...)

	assert.Equal(t, 2, set.Size())
	assert.False(t, set.IsFrozen())
	assert.True(t, set.Contains(procs[1]))
	assert.False(t, set.Contains(&TestProcess{ManualID: 27}))
}

func TestNewFrozenSet(t *testing.T) {
	procs := []Process{
		&TestProcess{ManualID: 10},
		&TestProcess{ManualID: 15},
	}
	set := NewFrozenSet(procs...)

	assert.Equal(t, 2, set.Size())
	assert.True(t, set.IsFrozen())
	assert.True(t, set.Contains(procs[1]))
	assert.False(t, set.Contains(&TestProcess{ManualID: 27}))
}

func TestSetCartesianUnion(t *testing.T) {
	kOfAProcs, kOfBProcs, expectedProcs := fixtureSetCartesianUnion()

	actual := SetCartesianUnion(*kOfAProcs, *kOfBProcs)
	assert.True(t, actual.IsEqual(expectedProcs), "Expected %s to be equal to %s", actual, expectedProcs)
}

func BenchmarkSetCartesianUnion(b *testing.B) {
	kOfAProcs, kOfBProcs, _ := fixtureSetCartesianUnion()

	b.ResetTimer()
	for _ = range b.N {
		SetCartesianUnion(*kOfAProcs, *kOfBProcs)
	}
}

func fixtureSetCartesianUnion() (*set.Generic[Set], *set.Generic[Set], *set.Generic[Set]) {
	// We'll use the cartesian union of two 3-out-of-4 selectors over partially
	// overlapping universes, to have a somewhat-representative-maybe example.

	// A = {0, 1, 2, 3}
	kOfA := [][]int{
		{0, 1, 2},
		{0, 1, 3},
		{0, 2, 3},
		{1, 2, 3},
	}
	kOfAProcs := set.NewGeneric(SetHasher)
	for _, ids := range kOfA {
		tmp := NewSet()
		for _, id := range ids {
			tmp.Add(&TestProcess{ManualID: ID(id)})
		}

		kOfAProcs.Add(*tmp)
	}

	// B = {2, 3, 4, 5}
	kOfB := [][]int{
		{2, 3, 4},
		{2, 3, 5},
		{2, 4, 5},
		{3, 4, 5},
	}
	kOfBProcs := set.NewGeneric(SetHasher)
	for _, ids := range kOfB {
		tmp := NewSet()
		for _, id := range ids {
			tmp.Add(&TestProcess{ManualID: ID(id)})
		}

		kOfBProcs.Add(*tmp)
	}

	expected := [][]int{
		{1, 2, 3, 5},
		{0, 1, 2, 4, 5},
		{0, 1, 2, 3, 4},
		{1, 2, 3, 4},
		{0, 1, 2, 3, 4, 5},
		{1, 2, 3, 4, 5},
		{0, 1, 3, 4, 5},
		{0, 2, 3, 4, 5},
		{0, 2, 3, 4},
		{0, 2, 3, 5},
		{0, 1, 2, 3, 5},
	}
	expectedProcs := set.NewGeneric(SetHasher)
	for _, ids := range expected {
		tmp := NewSet()
		for _, id := range ids {
			tmp.Add(&TestProcess{ManualID: ID(id)})
		}

		expectedProcs.Add(*tmp)
	}

	return kOfAProcs, kOfBProcs, expectedProcs
}
