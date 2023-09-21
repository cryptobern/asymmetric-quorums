package set

// CartesianUnion returns a new set which is the cartesian union of `a` and `b`.
//
// The cartesian union is the result of calculating the cartesian product of the two sets,
// followed by calculating the union of every two-tuple in the product.
//
// If `A` and `B` are sets, then the cartesian union is equal to the following set:
// { (a \cup b) : a \in A, b \in B }
func CartesianUnion[T comparable](a, b []*Set[T]) []*Set[T] {
	product := make([]*Set[T], 0, len(a)*len(b))

	for i := 0; i < len(a); i++ {
		for j := 0; j < len(b); j++ {
			union := a[i].Union(b[j])
			product = append(product, union)
		}
	}

	return product
}
