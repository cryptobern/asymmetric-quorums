package set

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestCartesianUnion(t *testing.T) {
	a := New(
		New[int](1, 2),
		New[int](3),
	)
	b := New(
		New[int](1, 4, 5),
		New[int](7),
		New[int](8, 2),
	)

	expected := New(
		// (1, 2) x
		New[int](1, 2, 4, 5), // (1, 4, 5)
		New[int](1, 2, 7),    // (7)
		New[int](1, 2, 8),    // (8, 2)

		// (3) x
		New[int](1, 3, 4, 5), // (1, 4, 5)
		New[int](3, 7),       // (7)
		New[int](2, 3, 8),    // (8, 2)
	)

	product := CartesianUnion(a, b)
	assert.Equal(t, 6, product.Size())
	assert.ElementsMatch(t, expected.Items(), product.Items())
}

func TestCartesianUnionVariadic(t *testing.T) {
	a := New(
		New[int](1, 2),
		New[int](3),
	)
	b := New(
		New[int](1, 4, 5),
		New[int](7),
		New[int](8, 2),
	)
	c := New(
		New[int](2, 7),
		New[int](1, 5),
	)

	expected := New(
		New[int](1, 2, 4, 5, 7), // (1, 2) x (1, 4, 5) x (2, 7)
		New[int](1, 2, 7),       // (1, 2) x (7)       x (2, 7)
		New[int](1, 2, 8, 7),    // (1, 2) x (8, 2)    x (2, 7)

		New[int](1, 2, 4, 5), // (1, 2) x (1, 4, 5) x (1, 5)
		New[int](1, 2, 7, 5), // (1, 2) x (7)       x (1, 5)
		New[int](1, 2, 8, 5), // (1, 2) x (8, 2)    x (1, 5)

		New[int](1, 3, 4, 5, 2, 7), // (3) x (1, 4, 5) x (2, 7)
		New[int](3, 7, 2),          // (3) x (7)       x (2, 7)
		New[int](2, 3, 8, 7),       // (3) x (8, 2)    x (2, 7)

		New[int](1, 3, 4, 5),    // (3) x (1, 4, 5) x (1, 5)
		New[int](3, 7, 1, 5),    // (3) x (7)       x (1, 5)
		New[int](2, 3, 8, 1, 5), // (3) x (8, 2)    x (1, 5)
	)

	product := CartesianUnion(a, b, c)
	assert.Equal(t, 12, product.Size())
	assert.ElementsMatch(t, expected.Items(), product.Items())
}

func TestCartesianUnionOneItem(t *testing.T) {
	a := New(
		New[int](1, 2),
		New[int](3),
	)

	product := CartesianUnion(a)
	assert.Equal(t, 2, product.Size())
	assert.ElementsMatch(t, a.Items(), product.Items())
}
