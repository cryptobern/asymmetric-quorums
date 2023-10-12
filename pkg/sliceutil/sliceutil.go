// Package sliceutil provides additional utility methods for working with slices.
package sliceutil

// ToPointer takes a slice of things and returns a slice of pointers
// to the same things.
func ToPointer[T any](input []T) []*T {
	out := make([]*T, len(input))

	for idx := 0; idx < len(input); idx++ {
		// Cannot use for ... range construct due to scope of loop variable
		out[idx] = &input[idx]
	}

	return out
}

// FromPointer takes a slice of pointers to things and returns a slice
// of the pointed-to things.
func FromPointer[T any](input []*T) []T {
	out := make([]T, len(input))

	for idx := 0; idx < len(input); idx++ {
		// Cannot use for ... range construct due to scope of loop variable
		out[idx] = *input[idx]
	}

	return out
}
