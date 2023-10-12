package sliceutil

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestToPointer(t *testing.T) {
	{
		in := []int{1, 2, 3, 4}
		expected := []*int{&in[0], &in[1], &in[2], &in[3]}

		assert.Equal(t, expected, ToPointer(in))
	}

	// Empty slice
	{
		in := []string{}
		expected := []*string{}

		assert.Equal(t, expected, ToPointer(in))
	}
}

func TestFromPointer(t *testing.T) {
	{
		a, b, c := 1, 10, 100
		in := []*int{&a, &b, &c}
		expected := []int{a, b, c}

		assert.Equal(t, expected, FromPointer(in))
	}

	// Empty slice
	{
		in := []*int{}
		expected := []int{}

		assert.Equal(t, expected, FromPointer(in))
	}
}
