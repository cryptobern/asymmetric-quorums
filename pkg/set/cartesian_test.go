package set

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestCartesianUnion(t *testing.T) {
	a := New(Hasher[int],
		*New[int](IntHasher, 1, 2),
		*New[int](IntHasher, 3),
	)
	b := New(Hasher[int],
		*New[int](IntHasher, 1, 4, 5),
		*New[int](IntHasher, 7),
		*New[int](IntHasher, 8, 2),
	)

	expected := New[Set[int]](Hasher[int],
		// (1, 2) x
		*New[int](IntHasher, 1, 2, 4, 5), // (1, 4, 5)
		*New[int](IntHasher, 1, 2, 7),    // (7)
		*New[int](IntHasher, 1, 2, 8),    // (8, 2)

		// (3) x
		*New[int](IntHasher, 1, 3, 4, 5), // (1, 4, 5)
		*New[int](IntHasher, 3, 7),       // (7)
		*New[int](IntHasher, 2, 3, 8),    // (8, 2)
	)

	product := CartesianUnion(a, b)
	checkSlicesOfSetsAreEqual(t, expected.Items(), product.Items())
}

func TestCartesianUnionVariadic(t *testing.T) {
	a := New(Hasher[int],
		*New[int](IntHasher, 1, 2),
		*New[int](IntHasher, 3),
	)
	b := New(Hasher[int],
		*New[int](IntHasher, 1, 4, 5),
		*New[int](IntHasher, 7),
		*New[int](IntHasher, 8, 2),
	)
	c := New(Hasher[int],
		*New[int](IntHasher, 2, 7),
		*New[int](IntHasher, 1, 5),
	)

	expected := New(Hasher[int],
		*New[int](IntHasher, 1, 2, 4, 5, 7), // (1, 2) x (1, 4, 5) x (2, 7)
		*New[int](IntHasher, 1, 2, 7),       // (1, 2) x (7)       x (2, 7)
		*New[int](IntHasher, 1, 2, 8, 7),    // (1, 2) x (8, 2)    x (2, 7)

		*New[int](IntHasher, 1, 2, 4, 5), // (1, 2) x (1, 4, 5) x (1, 5)
		*New[int](IntHasher, 1, 2, 7, 5), // (1, 2) x (7)       x (1, 5)
		*New[int](IntHasher, 1, 2, 8, 5), // (1, 2) x (8, 2)    x (1, 5)

		*New[int](IntHasher, 1, 3, 4, 5, 2, 7), // (3) x (1, 4, 5) x (2, 7)
		*New[int](IntHasher, 3, 7, 2),          // (3) x (7)       x (2, 7)
		*New[int](IntHasher, 2, 3, 8, 7),       // (3) x (8, 2)    x (2, 7)

		*New[int](IntHasher, 1, 3, 4, 5),    // (3) x (1, 4, 5) x (1, 5)
		*New[int](IntHasher, 3, 7, 1, 5),    // (3) x (7)       x (1, 5)
		*New[int](IntHasher, 2, 3, 8, 1, 5), // (3) x (8, 2)    x (1, 5)
	)

	product := CartesianUnion(a, b, c)
	checkSlicesOfSetsAreEqual(t, expected.Items(), product.Items())
}

func TestCartesianUnionOneItem(t *testing.T) {
	a := New(Hasher[int],
		*New[int](IntHasher, 1, 2),
		*New[int](IntHasher, 3),
	)

	product := CartesianUnion(a)
	assert.True(t, a.IsEqual(product))
}
