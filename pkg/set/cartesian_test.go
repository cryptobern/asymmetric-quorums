package set

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestCartesianUnion(t *testing.T) {
	a := []*Set[int]{
		New[int](1, 2),
		New[int](3),
	}

	b := []*Set[int]{
		New[int](1, 4, 5),
		New[int](7),
		New[int](8, 2),
	}

	expected := []*Set[int]{
		// (1, 2) x
		New[int](1, 2, 4, 5), // (1, 4, 5)
		New[int](1, 2, 7),    // (7)
		New[int](1, 2, 8),    // (8, 2)

		// (3) x
		New[int](1, 3, 4, 5), // (1, 4, 5)
		New[int](3, 7),       // (7)
		New[int](2, 3, 8),    // (8, 2)
	}

	product := CartesianUnion(a, b)
	assert.ElementsMatch(t, expected, product)
}
