package selector

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"gitlab.inf.unibe.ch/crypto/2023.asymmetric.consensus/asymmetric-quorums/pkg/process"
)

func TestThresholdEqual(t *testing.T) {
	p1 := &process.TestProcess{ManualID: 1}
	p2 := &process.TestProcess{ManualID: 2}
	p3 := &process.TestProcess{ManualID: 3}

	selector := checkedNewThreshold(t, 1, p1, p2)

	// Empty
	{
		assert.True(t, checkedNewThreshold(t, 0).Equal(checkedNewThreshold(t, 0)), "Expected empty explicit selectors to be equal.")
	}

	// Equal
	{
		other := checkedNewThreshold(t, 1, p1, p2)
		assert.True(t, selector.Equal(other), "Expected %s to be equal to %s", selector, other)
		assert.True(t, other.Equal(selector), "Expected %s to be equal to %s", other, selector)
	}

	// Missing item
	{
		other := checkedNewThreshold(t, 1, p2)
		assert.False(t, selector.Equal(other), "Expected %s to not be equal to %s", selector, other)
		assert.False(t, other.Equal(selector), "Expected %s to not be equal to %s", other, selector)
	}

	// Disjoint
	{
		other := checkedNewThreshold(t, 1, p3)
		assert.False(t, selector.Equal(other), "Expected %s to not be equal to %s", selector, other)
		assert.False(t, other.Equal(selector), "Expected %s to not be equal to %s", other, selector)
	}

	// Additional item
	{
		other := checkedNewThreshold(t, 1, p1, p2, p3)
		assert.False(t, selector.Equal(other), "Expected %s to not be equal to %s", selector, other)
		assert.False(t, other.Equal(selector), "Expected %s to not be equal to %s", other, selector)
	}

	// Different threshold value
	{
		other := checkedNewThreshold(t, 2, p1, p2)
		assert.False(t, selector.Equal(other), "Expected %s to not be equal to %s", selector, other)
		assert.False(t, other.Equal(selector), "Expected %s to not be equal to %s", other, selector)
	}
}

func TestThresholdIsSatisfied(t *testing.T) {
	p1 := &process.TestProcess{ManualID: 1}
	p2 := &process.TestProcess{ManualID: 2}
	p3 := &process.TestProcess{ManualID: 3}
	p4 := &process.TestProcess{ManualID: 4}

	selector := checkedNewThreshold(t, 2, p1, p2, p3)

	// Empty set
	assert.False(t, selector.IsSatisfied(*process.NewSet()))

	// Only one out of two
	assert.False(t, selector.IsSatisfied(*process.NewSet(p2)))

	// Only one out of two, plus superfluous one
	assert.False(t, selector.IsSatisfied(*process.NewSet(p2, p4)))

	// Sufficient matches
	assert.True(t, selector.IsSatisfied(*process.NewSet(p1, p2)))
	assert.True(t, selector.IsSatisfied(*process.NewSet(p2, p3)))

	// More than required
	assert.True(t, selector.IsSatisfied(*process.NewSet(p1, p2, p3)))

	// And some superfluous ones
	assert.True(t, selector.IsSatisfied(*process.NewSet(p1, p2, p4)))
}

func checkedNewThreshold(t *testing.T, anyOf int, processes ...process.Process) Threshold {
	out, err := NewThreshold(anyOf, processes...)
	if err != nil {
		t.Fatalf("Got error when calling NewThreshold: %v", err)
	}

	return out
}
