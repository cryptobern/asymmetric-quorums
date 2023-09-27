package set

// CartesianUnion returns a new set which is the cartesian union of `a` and `b`.
//
// The cartesian union is the result of calculating the cartesian product of the two sets,
// followed by calculating the union of every two-tuple in the product.
//
// If `A` and `B` are sets of sets, then the cartesian union is equal to the following set:
// { (a \cup b) : a \in A, b \in B }
func CartesianUnion[T Item](a, b *Set[*Set[T]]) *Set[*Set[T]] {
	product := New[*Set[T]]()

	for _, aItem := range a.Items() {
		for _, bItem := range b.Items() {
			union := aItem.Union(bItem)
			product.Add(union)
		}
	}

	return product
}
