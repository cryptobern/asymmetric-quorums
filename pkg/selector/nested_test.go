package selector

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"gitlab.inf.unibe.ch/crypto/2023.asymmetric.consensus/asymmetric-quorums/pkg/process"
)

func TestNestedEqual(t *testing.T) {
	p1 := &process.TestProcess{ManualID: 1}
	p2 := &process.TestProcess{ManualID: 2}
	p3 := &process.TestProcess{ManualID: 3}
	p4 := &process.TestProcess{ManualID: 4}
	p5 := &process.TestProcess{ManualID: 5}
	p6 := &process.TestProcess{ManualID: 6}
	p7 := &process.TestProcess{ManualID: 7}

	t1 := checkedNewThreshold(t, 2, p1, p2, p3)
	e1 := NewExplicit(p4, p5)
	e2 := NewExplicit(p6)
	e3 := NewExplicit(p7)

	selector := checkedNewNested(t, 2, t1, e1, e2)

	// Empty
	{
		assert.True(t, checkedNewNested(t, 0).Equal(checkedNewNested(t, 0)), "Expected empty explicit selectors to be equal.")
	}

	// Equal
	{
		other := checkedNewNested(t, 2, t1, e1, e2)
		assert.True(t, selector.Equal(other), "Expected %s to be equal to %s", selector, other)
		assert.True(t, other.Equal(selector), "Expected %s to be equal to %s", other, selector)
	}

	// Missing item
	{
		other := checkedNewNested(t, 2, t1, e2)
		assert.False(t, selector.Equal(other), "Expected %s to not be equal to %s", selector, other)
		assert.False(t, other.Equal(selector), "Expected %s to not be equal to %s", other, selector)
	}

	// Disjoint
	{
		other := checkedNewNested(t, 1, e3)
		assert.False(t, selector.Equal(other), "Expected %s to not be equal to %s", selector, other)
		assert.False(t, other.Equal(selector), "Expected %s to not be equal to %s", other, selector)
	}

	// Additional item
	{
		other := checkedNewNested(t, 2, t1, e1, e2, e3)
		assert.False(t, selector.Equal(other), "Expected %s to not be equal to %s", selector, other)
		assert.False(t, other.Equal(selector), "Expected %s to not be equal to %s", other, selector)
	}

	// Different threshold value
	{
		other := checkedNewNested(t, 1, t1, e1, e2)
		assert.False(t, selector.Equal(other), "Expected %s to not be equal to %s", selector, other)
		assert.False(t, other.Equal(selector), "Expected %s to not be equal to %s", other, selector)
	}
}

func TestNestedIsSatisfied(t *testing.T) {
	p1 := &process.TestProcess{ManualID: 1}
	p2 := &process.TestProcess{ManualID: 2}
	p3 := &process.TestProcess{ManualID: 3}
	p4 := &process.TestProcess{ManualID: 4}
	p5 := &process.TestProcess{ManualID: 5}
	p6 := &process.TestProcess{ManualID: 6}
	p7 := &process.TestProcess{ManualID: 7}

	t1 := checkedNewThreshold(t, 2, p1, p2, p3)
	e1 := NewExplicit(p4, p5)
	e2 := NewExplicit(p6)

	// 2-of:
	//   2-of: p1, p2, p3
	//   all:  p4, p5
	//   all:  p6
	selector := checkedNewNested(t, 2, t1, e1, e2)

	// Empty set
	assert.False(t, selector.IsSatisfied(*process.NewSet()))

	// Only one out of two
	assert.False(t, selector.IsSatisfied(*process.NewSet(p4, p5)))
	assert.False(t, selector.IsSatisfied(*process.NewSet(p4, p5, p1)))

	// Only one out of two, plus superfluous one
	assert.False(t, selector.IsSatisfied(*process.NewSet(p4, p5, p1, p7)))

	// Sufficient matches
	assert.True(t, selector.IsSatisfied(*process.NewSet(p1, p2, p4, p5)))
	assert.True(t, selector.IsSatisfied(*process.NewSet(p1, p3, p4, p5)))
	assert.True(t, selector.IsSatisfied(*process.NewSet(p2, p3, p6)))
	assert.True(t, selector.IsSatisfied(*process.NewSet(p4, p5, p6)))

	// More than required
	assert.True(t, selector.IsSatisfied(*process.NewSet(p1, p2, p3, p4, p5)))

	// And some superfluous ones
	assert.True(t, selector.IsSatisfied(*process.NewSet(p2, p3, p4, p5, p7)))
}

func checkedNewNested(t *testing.T, anyOf int, inner ...Selector) Nested {
	out, err := NewNested(anyOf, inner...)
	if err != nil {
		t.Fatalf("Got error when calling NewNested: %v", err)
	}

	return out
}
