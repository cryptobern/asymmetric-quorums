package process

// WalkPowersetTree will walk along a tree representation of the powerset of a
// process set containing `n` processes, with identifiers `1` through `n`.
//
// The tree is structured such that each node of the tree corresponds to an element
// of the powerset, that is to a subset of the set. The subtree of said element consists
// of all the elements of the powerset which are a superset of the element.
//
// As an example consider the set `X = {1, 2, 3}`. If at the node which corresponds to
// the subset `{1}`, the subtree below said node will contain the nodes corresponding
// to subsets `{1, 2}`, `{1, 3}` and `{1, 2, 3}` respectively.
//
// `process` will be invoked for each element of the powerset which is encountered. If
// `process` returns `true`, the subtree below that node - i.e. the supersets of that set -
// will be explored as well. If it returns `false`, this subtree will be skipped.
//
// In the example above, if `process`, when invoked with the set `{1}` were to return false,
// it would never be invoked with the sets `{1, 2}`, `{1, 3}` and `{1, 2, 3}` respectively.
func WalkPowersetTree(n uint, process func(subset *Set, depth uint) bool) {
	walkPowersetTree(n, 0, *NewSet(), process, false)
}

func walkPowersetTree(n uint, depth uint, currentSet Set, process func(subset *Set, depth uint) bool, viaRightEdge bool) {
	// We skipp calling `process` if we got here via a right edge,
	// as in this case it was already called with the same set before.
	if !viaRightEdge {
		// Don't walk subtree if `process` returns false
		if !process(&currentSet, depth) {
			return
		}
	}

	if depth == n {
		// Reached a leaf node, nothing left to walk
		return
	}

	// Walk left subtree
	setLeft := *currentSet.Clone()
	setLeft.Add(&TestProcess{ManualID: ID(depth + 1)})
	walkPowersetTree(n, depth+1, setLeft, process, false)

	// Walk right subtree
	walkPowersetTree(n, depth+1, currentSet, process, true)
}
