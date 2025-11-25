package set

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestCartesianUnion(t *testing.T) {
	a := NewGeneric(GenericHasher[int],
		*NewGeneric[int](IntHasher, 1, 2),
		*NewGeneric[int](IntHasher, 3),
	)
	b := NewGeneric(GenericHasher[int],
		*NewGeneric[int](IntHasher, 1, 4, 5),
		*NewGeneric[int](IntHasher, 7),
		*NewGeneric[int](IntHasher, 8, 2),
	)

	expected := NewGeneric[Generic[int]](GenericHasher[int],
		// (1, 2) x
		*NewGeneric[int](IntHasher, 1, 2, 4, 5), // (1, 4, 5)
		*NewGeneric[int](IntHasher, 1, 2, 7),    // (7)
		*NewGeneric[int](IntHasher, 1, 2, 8),    // (8, 2)

		// (3) x
		*NewGeneric[int](IntHasher, 1, 3, 4, 5), // (1, 4, 5)
		*NewGeneric[int](IntHasher, 3, 7),       // (7)
		*NewGeneric[int](IntHasher, 2, 3, 8),    // (8, 2)
	)

	product := CartesianUnion(a, b)
	checkSlicesOfSetsAreEqual(t, expected.ItemSlice(), product.ItemSlice())
}

func TestCartesianUnionVariadic(t *testing.T) {
	a := NewGeneric(GenericHasher[int],
		*NewGeneric[int](IntHasher, 1, 2),
		*NewGeneric[int](IntHasher, 3),
	)
	b := NewGeneric(GenericHasher[int],
		*NewGeneric[int](IntHasher, 1, 4, 5),
		*NewGeneric[int](IntHasher, 7),
		*NewGeneric[int](IntHasher, 8, 2),
	)
	c := NewGeneric(GenericHasher[int],
		*NewGeneric[int](IntHasher, 2, 7),
		*NewGeneric[int](IntHasher, 1, 5),
	)

	expected := NewGeneric(GenericHasher[int],
		*NewGeneric[int](IntHasher, 1, 2, 4, 5, 7), // (1, 2) x (1, 4, 5) x (2, 7)
		*NewGeneric[int](IntHasher, 1, 2, 7),       // (1, 2) x (7)       x (2, 7)
		*NewGeneric[int](IntHasher, 1, 2, 8, 7),    // (1, 2) x (8, 2)    x (2, 7)

		*NewGeneric[int](IntHasher, 1, 2, 4, 5), // (1, 2) x (1, 4, 5) x (1, 5)
		*NewGeneric[int](IntHasher, 1, 2, 7, 5), // (1, 2) x (7)       x (1, 5)
		*NewGeneric[int](IntHasher, 1, 2, 8, 5), // (1, 2) x (8, 2)    x (1, 5)

		*NewGeneric[int](IntHasher, 1, 3, 4, 5, 2, 7), // (3) x (1, 4, 5) x (2, 7)
		*NewGeneric[int](IntHasher, 3, 7, 2),          // (3) x (7)       x (2, 7)
		*NewGeneric[int](IntHasher, 2, 3, 8, 7),       // (3) x (8, 2)    x (2, 7)

		*NewGeneric[int](IntHasher, 1, 3, 4, 5),    // (3) x (1, 4, 5) x (1, 5)
		*NewGeneric[int](IntHasher, 3, 7, 1, 5),    // (3) x (7)       x (1, 5)
		*NewGeneric[int](IntHasher, 2, 3, 8, 1, 5), // (3) x (8, 2)    x (1, 5)
	)

	product := CartesianUnion(a, b, c)
	checkSlicesOfSetsAreEqual(t, expected.ItemSlice(), product.ItemSlice())
}

func TestCartesianUnionOneItem(t *testing.T) {
	a := NewGeneric(GenericHasher[int],
		*NewGeneric[int](IntHasher, 1, 2),
		*NewGeneric[int](IntHasher, 3),
	)

	product := CartesianUnion(a)
	assert.True(t, a.IsEqual(product))
}
