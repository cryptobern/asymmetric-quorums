package selector

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"gitlab.inf.unibe.ch/crypto/2023.asymmetric.consensus/asymmetric-quorums/pkg/process"
)

func TestNestedImplementsInterface(t *testing.T) {
	assert.Implements(t, (*Selector)(nil), Nested{})
}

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
	//   2-of: p0, p1, p2
	//   all:  p3, p4
	//   all:  p5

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

func TestNestedIntersects(t *testing.T) {
	ps, _, _, selector := nestedTestData(t)
	// 2-of:
	//   2-of: p0, p1, p2
	//   all:  p3, p4
	//   all:  p5

	// Not intersecting anything
	assert.False(t, selector.Intersects(*process.NewSet(ps[6])))

	// Not guaranteed to intersect any of the selectors
	assert.False(t, selector.Intersects(*process.NewSet(ps[0])))

	// Not guaranteed to intersect sufficiently many inner selectors
	assert.False(t, selector.Intersects(*process.NewSet(ps[0], ps[3])))

	// Intersecting the two explicits, of which at least one will be contained in the outer
	assert.True(t, selector.Intersects(*process.NewSet(ps[1], ps[3], ps[5])))

	// Intersecting the threshold and an explicit
	assert.True(t, selector.Intersects(*process.NewSet(ps[1], ps[2], ps[5])))

	// The universe will for sure intersect any set :)
	assert.True(t, selector.Intersects(*process.NewSet(ps...)))
}

func TestNestedExpand(t *testing.T) {
	ps, _, _, selector := nestedTestData(t)
	// 2-of:
	//   2-of: p0, p1, p2
	//   all:  p3, p4
	//   all:  p5

	// Expanded: {
	//   // 2-of {0, 1, 2} and {3, 4}
	//   { 0, 1, 3, 4 },
	//   { 0, 2, 3, 4 },
	//   { 1, 2, 3, 4 },
	//
	//   // 2-of {0, 1, 2} and {5}
	//   { 0, 1, 5 },
	//   { 0, 2, 5 },
	//   { 1, 2, 5 },
	//
	//   // {3, 4} and {5}
	//   { 3, 4, 5 },
	// }
	expected := NewExplicitSet(
		NewExplicit(ps[0], ps[1], ps[3], ps[4]),
		NewExplicit(ps[0], ps[2], ps[3], ps[4]),
		NewExplicit(ps[1], ps[2], ps[3], ps[4]),

		NewExplicit(ps[0], ps[1], ps[5]),
		NewExplicit(ps[0], ps[2], ps[5]),
		NewExplicit(ps[1], ps[2], ps[5]),

		NewExplicit(ps[3], ps[4], ps[5]),
	)

	actual := selector.Expand()

	assert.True(t, actual.IsEqual(&expected), "Expected %s to be equal to %s", actual, expected)
}

func checkedNewNested(t *testing.T, anyOf int, inner ...Selector) Nested {
	out, err := NewNested(anyOf, inner...)
	if err != nil {
		t.Fatalf("Got error when calling NewNested: %v", err)
	}

	return out
}

func nestedTestData(t *testing.T) ([]process.Process, []Threshold, []Explicit, Nested) {
	p0 := &process.TestProcess{ManualID: 0}
	p1 := &process.TestProcess{ManualID: 1}
	p2 := &process.TestProcess{ManualID: 2}
	p3 := &process.TestProcess{ManualID: 3}
	p4 := &process.TestProcess{ManualID: 4}
	p5 := &process.TestProcess{ManualID: 5}
	p6 := &process.TestProcess{ManualID: 6}

	ps := []process.Process{p0, p1, p2, p3, p4, p5, p6}

	t1 := checkedNewThreshold(t, 2, p0, p1, p2)
	e1 := NewExplicit(p3, p4)
	e2 := NewExplicit(p5)
	e3 := NewExplicit(p6)

	selector := checkedNewNested(t, 2, t1, e1, e2)

	return ps, []Threshold{t1}, []Explicit{e1, e2, e3}, selector
}
