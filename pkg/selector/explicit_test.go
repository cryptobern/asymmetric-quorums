package selector

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"gitlab.inf.unibe.ch/crypto/2023.asymmetric.consensus/asymmetric-quorums/pkg/process"
)

func TestExplicitEqual(t *testing.T) {
	p1 := &process.TestProcess{ManualID: 1}
	p2 := &process.TestProcess{ManualID: 2}
	p3 := &process.TestProcess{ManualID: 3}

	selector := NewExplicit(p1, p2)

	// Empty
	{
		assert.True(t, NewExplicit().Equal(NewExplicit()), "Expected empty explicit selectors to be equal.")
	}

	// Equal
	{
		other := NewExplicit(p1, p2)
		assert.True(t, selector.Equal(other), "Expected %s to be equal to %s", selector, other)
		assert.True(t, other.Equal(selector), "Expected %s to be equal to %s", other, selector)
	}

	// Missing item
	{
		other := NewExplicit(p2)
		assert.False(t, selector.Equal(other), "Expected %s to not be equal to %s", selector, other)
		assert.False(t, other.Equal(selector), "Expected %s to not be equal to %s", other, selector)
	}

	// Disjoint
	{
		other := NewExplicit(p3)
		assert.False(t, selector.Equal(other), "Expected %s to not be equal to %s", selector, other)
		assert.False(t, other.Equal(selector), "Expected %s to not be equal to %s", other, selector)
	}

	// Additional item
	{
		other := NewExplicit(p1, p2, p3)
		assert.False(t, selector.Equal(other), "Expected %s to not be equal to %s", selector, other)
		assert.False(t, other.Equal(selector), "Expected %s to not be equal to %s", other, selector)
	}
}

func TestExplicitIsSatisfied(t *testing.T) {
	p1 := &process.TestProcess{ManualID: 1}
	p2 := &process.TestProcess{ManualID: 2}
	p3 := &process.TestProcess{ManualID: 3}

	selector := NewExplicit(p1, p2)

	// Not satisfied by empty set
	assert.False(t, selector.IsSatisfied(*process.NewSet()))

	// Missing p2
	assert.False(t, selector.IsSatisfied(*process.NewSet(p1)))

	// Missing p2 and superfluous element
	assert.False(t, selector.IsSatisfied(*process.NewSet(p1, p3)))

	// Exact match
	assert.True(t, selector.IsSatisfied(*process.NewSet(p1, p2)))

	// Superset
	assert.True(t, selector.IsSatisfied(*process.NewSet(p1, p2, p3)))
}
