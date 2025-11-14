package selector

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"gitlab.inf.unibe.ch/crypto/2023.asymmetric.consensus/asymmetric-quorums/pkg/process"
)

func TestNestedEqual(t *testing.T) {
	ps, ts, es, selector := nestedTestData(t)
	_ = ps

	// Empty
	{
		assert.True(t, checkedNewNested(t, 0).Equal(checkedNewNested(t, 0)), "Expected empty explicit selectors to be equal.")
	}

	// Equal
	{
		other := checkedNewNested(t, 2, ts[0], es[0], es[1])
		assert.True(t, selector.Equal(other), "Expected %s to be equal to %s", selector, other)
		assert.True(t, other.Equal(selector), "Expected %s to be equal to %s", other, selector)
	}

	// Missing item
	{
		other := checkedNewNested(t, 2, ts[0], es[1])
		assert.False(t, selector.Equal(other), "Expected %s to not be equal to %s", selector, other)
		assert.False(t, other.Equal(selector), "Expected %s to not be equal to %s", other, selector)
	}

	// Disjoint
	{
		other := checkedNewNested(t, 1, es[2])
		assert.False(t, selector.Equal(other), "Expected %s to not be equal to %s", selector, other)
		assert.False(t, other.Equal(selector), "Expected %s to not be equal to %s", other, selector)
	}

	// Additional item
	{
		other := checkedNewNested(t, 2, ts[0], es[0], es[1], es[2])
		assert.False(t, selector.Equal(other), "Expected %s to not be equal to %s", selector, other)
		assert.False(t, other.Equal(selector), "Expected %s to not be equal to %s", other, selector)
	}

	// Different threshold value
	{
		other := checkedNewNested(t, 1, ts[0], es[0], es[1])
		assert.False(t, selector.Equal(other), "Expected %s to not be equal to %s", selector, other)
		assert.False(t, other.Equal(selector), "Expected %s to not be equal to %s", other, selector)
	}
}

func TestNestedIsSatisfied(t *testing.T) {
	ps, ts, es, selector := nestedTestData(t)
	_ = ts
	_ = es
	// 2-of:
	//   2-of: p1, p2, p3
	//   all:  p4, p5
	//   all:  p6

	// Empty set
	assert.False(t, selector.IsSatisfied(*process.NewSet()))

	// Only one out of two
	assert.False(t, selector.IsSatisfied(*process.NewSet(ps[3], ps[4])))
	assert.False(t, selector.IsSatisfied(*process.NewSet(ps[3], ps[4], ps[0])))

	// Only one out of two, plus superfluous one
	assert.False(t, selector.IsSatisfied(*process.NewSet(ps[3], ps[4], ps[0], ps[6])))

	// Sufficient matches
	assert.True(t, selector.IsSatisfied(*process.NewSet(ps[0], ps[1], ps[3], ps[4])))
	assert.True(t, selector.IsSatisfied(*process.NewSet(ps[0], ps[2], ps[3], ps[4])))
	assert.True(t, selector.IsSatisfied(*process.NewSet(ps[1], ps[2], ps[5])))
	assert.True(t, selector.IsSatisfied(*process.NewSet(ps[3], ps[4], ps[5])))

	// More than required
	assert.True(t, selector.IsSatisfied(*process.NewSet(ps[0], ps[1], ps[2], ps[3], ps[4])))

	// And some superfluous ones
	assert.True(t, selector.IsSatisfied(*process.NewSet(ps[1], ps[2], ps[3], ps[4], ps[6])))
}

func TestNestedExpand(t *testing.T) {
	assert.Fail(t, "Not yet implemented")
}

func checkedNewNested(t *testing.T, anyOf int, inner ...Selector) Nested {
	out, err := NewNested(anyOf, inner...)
	if err != nil {
		t.Fatalf("Got error when calling NewNested: %v", err)
	}

	return out
}

func nestedTestData(t *testing.T) ([]process.Process, []Threshold, []Explicit, Nested) {
	p1 := &process.TestProcess{ManualID: 0}
	p2 := &process.TestProcess{ManualID: 1}
	p3 := &process.TestProcess{ManualID: 2}
	p4 := &process.TestProcess{ManualID: 3}
	p5 := &process.TestProcess{ManualID: 4}
	p6 := &process.TestProcess{ManualID: 5}
	p7 := &process.TestProcess{ManualID: 6}

	ps := []process.Process{p1, p2, p3, p4, p5, p6, p7}

	t1 := checkedNewThreshold(t, 2, p1, p2, p3)
	e1 := NewExplicit(p4, p5)
	e2 := NewExplicit(p6)
	e3 := NewExplicit(p7)

	selector := checkedNewNested(t, 2, t1, e1, e2)

	return ps, []Threshold{t1}, []Explicit{e1, e2, e3}, selector
}
