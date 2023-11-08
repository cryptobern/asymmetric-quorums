package process

import "gitlab.inf.unibe.ch/crypto/2023.asymmetric.consensus/asymmetric-quorums/pkg/stack"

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
	// Rather than implementing the tree walk by recursion, which would be more elegant,
	// we use a custom stack.
	//
	// On the one hand this prevents having to pay the cost of recursion if the
	// size of the universe becomes large. More importantly it vastly simplifies
	// analysis of the code with e.g. profiling utilities, as the stack depth is
	// much smaller.
	type stackFrame struct {
		depth        uint
		currentSet   Set
		viaRightEdge bool
	}

	stack := stack.New[stackFrame](64)
	stack.Push(stackFrame{
		depth:        0,
		currentSet:   *NewSet(),
		viaRightEdge: false,
	})

	for stack.Size() > 0 {
		args := stack.Pop()

		// We skip calling `process` if we got here via a right edge,
		// as in this case it was already called with the same set before.
		if !args.viaRightEdge {
			// Don't walk subtree if `process` returns false
			if !process(&args.currentSet, args.depth) {
				continue
			}
		}

		if args.depth == n {
			// Reached a leaf node, nothing left to walk
			continue
		}

		// Walk right subtree
		stack.Push(stackFrame{
			depth:        args.depth + 1,
			currentSet:   args.currentSet,
			viaRightEdge: true,
		})

		// Walk left subtree
		setLeft := *args.currentSet.Clone()
		setLeft.Add(&TestProcess{ManualID: ID(args.depth + 1)})
		stack.Push(stackFrame{
			depth:        args.depth + 1,
			currentSet:   setLeft,
			viaRightEdge: false,
		})

	}

}
