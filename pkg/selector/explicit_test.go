package selector

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"gitlab.inf.unibe.ch/crypto/2023.asymmetric.consensus/asymmetric-quorums/pkg/process"
)

func TestExplicitImplementsInterface(t *testing.T) {
	assert.Implements(t, (*Selector)(nil), NewExplicit())
}

func TestExplicitEqual(t *testing.T) {
	ps, selector := explicitTestdata()

	// Empty
	{
		assert.True(t, NewExplicit().Equal(NewExplicit()), "Expected empty explicit selectors to be equal.")
	}

	// Equal
	{
		other := NewExplicit(ps[0], ps[1])
		assert.True(t, selector.Equal(other), "Expected %s to be equal to %s", selector, other)
		assert.True(t, other.Equal(selector), "Expected %s to be equal to %s", other, selector)
	}

	// Missing item
	{
		other := NewExplicit(ps[1])
		assert.False(t, selector.Equal(other), "Expected %s to not be equal to %s", selector, other)
		assert.False(t, other.Equal(selector), "Expected %s to not be equal to %s", other, selector)
	}

	// Disjoint
	{
		other := NewExplicit(ps[2])
		assert.False(t, selector.Equal(other), "Expected %s to not be equal to %s", selector, other)
		assert.False(t, other.Equal(selector), "Expected %s to not be equal to %s", other, selector)
	}

	// Additional item
	{
		other := NewExplicit(ps[0], ps[1], ps[2])
		assert.False(t, selector.Equal(other), "Expected %s to not be equal to %s", selector, other)
		assert.False(t, other.Equal(selector), "Expected %s to not be equal to %s", other, selector)
	}
}

func TestExplicitIsSatisfied(t *testing.T) {
	ps, selector := explicitTestdata()

	// Not satisfied by empty set
	assert.False(t, selector.IsSatisfied(*process.NewSet()))

	// Missing p2
	assert.False(t, selector.IsSatisfied(*process.NewSet(ps[0])))

	// Missing p2 and superfluous element
	assert.False(t, selector.IsSatisfied(*process.NewSet(ps[0], ps[2])))

	// Exact match
	assert.True(t, selector.IsSatisfied(*process.NewSet(ps[0], ps[1])))

	// Superset
	assert.True(t, selector.IsSatisfied(*process.NewSet(ps[0], ps[1], ps[2])))
}

func TestExplicitIntersects(t *testing.T) {
	ps, selector := explicitTestdata()

	assert.True(t, selector.Intersects(*process.NewSet(ps[0])))
	assert.True(t, selector.Intersects(*process.NewSet(ps[0], ps[1])))

	assert.False(t, selector.Intersects(*process.NewSet(ps[2])))
}

func TestExplicitExpand(t *testing.T) {
	{
		// Empty selector
		selector := NewExplicit()
		expected := NewExplicitSet(selector)
		actual := selector.Expand()
		assert.True(t, actual.IsEqual(&expected), "Expected %s to be equal to %s but was not", actual, expected)
	}

	{
		// Selector with processes inside
		_, selector := explicitTestdata()
		expected := NewExplicitSet(selector)
		actual := selector.Expand()
		assert.True(t, actual.IsEqual(&expected), "Expected %s to be equal to %s but was not", actual, expected)
	}
}

func explicitTestdata() ([]process.Process, Explicit) {
	p0 := &process.TestProcess{ManualID: 0}
	p1 := &process.TestProcess{ManualID: 1}
	p2 := &process.TestProcess{ManualID: 2}

	selector := NewExplicit(p0, p1)

	return []process.Process{p0, p1, p2}, selector
}
