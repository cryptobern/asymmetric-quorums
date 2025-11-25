package set

// CartesianUnion returns a new set which is the cartesian union of `a` and `b`.
//
// The cartesian union is the result of calculating the cartesian product of the two sets,
// followed by calculating the union of every two-tuple in the product.
//
// If `A` and `B` are sets of sets, then the cartesian union is equal to the following set:
// { (a \cup b) : a \in A, b \in B }
func CartesianUnion[T any](sets ...*Generic[Generic[T]]) *Generic[Generic[T]] {
	product := sets[0]

	for _, set := range sets[1:] {
		newProduct := NewGeneric[Generic[T]](set.hasher)

		for _, setItem := range set.ItemSlice() {
			for _, productItem := range product.ItemSlice() {
				union := setItem.Union(&productItem)
				newProduct.Add(*union)
			}
		}

		product = newProduct
	}

	return product
}
