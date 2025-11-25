package selector

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"gitlab.inf.unibe.ch/crypto/2023.asymmetric.consensus/asymmetric-quorums/pkg/process"
)

func TestThresholdImplementsInterface(t *testing.T) {
	assert.Implements(t, (*Selector)(nil), Threshold{})
}

func TestNewThreshold(t *testing.T) {
	p0 := &process.TestProcess{ManualID: 0}
	p1 := &process.TestProcess{ManualID: 1}
	p2 := &process.TestProcess{ManualID: 2}

	{
		// Negative any-of
		_, err := NewThreshold(-2, p0, p1, p2)
		assert.Error(t, err)
	}

	{
		// Zero any-of
		_, err := NewThreshold(0, p0, p1, p2)
		assert.Error(t, err)
	}

	{
		// Any-of larger than number of processes
		_, err := NewThreshold(4, p0, p1, p2)
		assert.Error(t, err)
	}

	{
		// Happy case
		_, err := NewThreshold(1, p0, p1, p2)
		assert.NoError(t, err)

		_, err = NewThreshold(3, p0, p1, p2)
		assert.NoError(t, err)
	}
}

func TestThresholdEqual(t *testing.T) {
	ps, selector := thresholdTestData(t)

	// Equal
	{
		other := checkedNewThreshold(t, 2, ps[0], ps[1], ps[2])
		assert.True(t, selector.Equal(other), "Expected %s to be equal to %s", selector, other)
		assert.True(t, other.Equal(selector), "Expected %s to be equal to %s", other, selector)
	}

	// Missing item
	{
		other := checkedNewThreshold(t, 2, ps[0], ps[1])
		assert.False(t, selector.Equal(other), "Expected %s to not be equal to %s", selector, other)
		assert.False(t, other.Equal(selector), "Expected %s to not be equal to %s", other, selector)
	}

	// Disjoint
	{
		other := checkedNewThreshold(t, 1, ps[3])
		assert.False(t, selector.Equal(other), "Expected %s to not be equal to %s", selector, other)
		assert.False(t, other.Equal(selector), "Expected %s to not be equal to %s", other, selector)
	}

	// Additional item
	{
		other := checkedNewThreshold(t, 2, ps[0], ps[1], ps[2], ps[3])
		assert.False(t, selector.Equal(other), "Expected %s to not be equal to %s", selector, other)
		assert.False(t, other.Equal(selector), "Expected %s to not be equal to %s", other, selector)
	}

	// Different threshold value
	{
		other := checkedNewThreshold(t, 3, ps[0], ps[1], ps[2])
		assert.False(t, selector.Equal(other), "Expected %s to not be equal to %s", selector, other)
		assert.False(t, other.Equal(selector), "Expected %s to not be equal to %s", other, selector)
	}
}

func TestThresholdIsSatisfied(t *testing.T) {
	ps, selector := thresholdTestData(t)

	// Empty set
	assert.False(t, selector.IsSatisfied(*process.NewSet()))

	// Only one out of two
	assert.False(t, selector.IsSatisfied(*process.NewSet(ps[1])))

	// Only one out of two, plus superfluous one
	assert.False(t, selector.IsSatisfied(*process.NewSet(ps[1], ps[3])))

	// Sufficient matches
	assert.True(t, selector.IsSatisfied(*process.NewSet(ps[0], ps[1])))
	assert.True(t, selector.IsSatisfied(*process.NewSet(ps[1], ps[2])))

	// More than required
	assert.True(t, selector.IsSatisfied(*process.NewSet(ps[0], ps[1], ps[2])))

	// And some superfluous ones
	assert.True(t, selector.IsSatisfied(*process.NewSet(ps[0], ps[1], ps[3])))
}

func TestThresholdIntersects(t *testing.T) {
	ps, selector := thresholdTestData(t)

	// Completely disjoint
	assert.False(t, selector.Intersects(*process.NewSet(ps[3])))

	// Too few, e.g. {0, 1} is an element of the threshold selector, yet it won't intersect
	assert.False(t, selector.Intersects(*process.NewSet(ps[2])))

	// Minimal kernel
	assert.True(t, selector.Intersects(*process.NewSet(ps[0], ps[1])))

	// Non-minimal kernel
	assert.True(t, selector.Intersects(*process.NewSet(ps[0], ps[1], ps[2])))
}

func TestThresholdExpand(t *testing.T) {
	// 2-out-of-2 selector, essentially a glorified explicit selector
	{
		p0 := &process.TestProcess{ManualID: 0}
		p1 := &process.TestProcess{ManualID: 1}
		selector := checkedNewThreshold(t, 2, p0, p1)

		expected := NewExplicitSet(NewExplicit(p0, p1))
		actual := selector.Expand()

		assert.True(t, expected.IsEqual(&actual), "Expected %s to be equal to %s", actual, expected)
	}

	// 2-out-of { p0, p1, p2 }
	{
		ps, selector := thresholdTestData(t)

		expected := NewExplicitSet(
			NewExplicit(ps[0], ps[1]),
			NewExplicit(ps[0], ps[2]),
			NewExplicit(ps[1], ps[2]),
		)

		actual := selector.Expand()

		assert.True(t, expected.IsEqual(&actual), "Expected %s to be equal to %s", actual, expected)
	}
}

func BenchmarkThresholdExpand(b *testing.B) {
	ps := make([]process.Process, 0, 30)
	for i := range 30 {
		ps = append(ps, &process.TestProcess{ManualID: process.ID(i)})
	}

	selector, err := NewThreshold(5, ps...)
	if err != nil {
		b.Fatalf("Got error when calling NewThreshold: %v", err)
	}

	for b.Loop() {
		selector.Expand()
	}
}

func checkedNewThreshold(t *testing.T, anyOf int, processes ...process.Process) Threshold {
	out, err := NewThreshold(anyOf, processes...)
	if err != nil {
		t.Fatalf("Got error when calling NewThreshold: %v", err)
	}

	return out
}

func thresholdTestData(t *testing.T) ([]process.Process, Threshold) {
	p0 := &process.TestProcess{ManualID: 1}
	p1 := &process.TestProcess{ManualID: 2}
	p2 := &process.TestProcess{ManualID: 3}
	p3 := &process.TestProcess{ManualID: 4}

	selector := checkedNewThreshold(t, 2, p0, p1, p2)

	return []process.Process{p0, p1, p2, p3}, selector
}
