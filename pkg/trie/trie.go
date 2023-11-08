// Package trie provides an n-ary trie data structure.
//
// This implementation is heavily optimized for being able to efficiently store
// bit sequences, and check whether one bit sequence is a 'subset' of another. Given
// two bit sequences `a` and `b`, `a` is a 'subset' of `b` iff, for every bit of `a`
// which is equal to 1, the corresponding bit of `b` is also set to 1.
//
// In terms of bitwise operators, `a` is a subset of `b` iff `a & b = a`, or equivalently
// iff `a | b = b`.
//
// The intended use-case of this trie is for efficiently checking the 'is subset of' relation
// of many bitmap sets at once.
//
// This trie is not a KV-store in that it doesn't allow to attach values to any of the
// stored keys. It is also unlikely to be the most efficient way to implement a trie
// for other kinds of data.
package trie

import (
	"fmt"

	"gitlab.inf.unibe.ch/crypto/2023.asymmetric.consensus/asymmetric-quorums/pkg/stack"
)

// fanout is the fanout factor of the trie, that is the (maximum) number of child nodes a node can have.
//
// If set to two, the trie will be a binary tree. Smaller values will tend to allow for more compact
// storage of bit sequences due to more chances of deduplication, but will lead to a larger tree
// depth.
//
// This must be a power of two.
//
// Values other than two are currently not supported.
const fanout = 2

// Trie is an implementation of an n-ary trie data structure.
type Trie struct {
	root       *Node
	nodeCount  int
	itemLength int
	// We keep one shared version of the stack, to prevent having to allocate
	// a new one ever time one of the trie's methods is invoked.
	walkStack stack.Stack[stackFrame]
}

// stackFrame keeps track of variables used by trie traversal algorithms.
type stackFrame struct {
	node  *Node
	depth int
	index int
}

// New initializes a new instance of [Trie].
//
// itemLength specifies the length, in multiples of 8 bytes, which bitmaps
// stored in the trie will have.
func New(itemLength int) *Trie {
	return &Trie{
		root:       &Node{},
		itemLength: itemLength,
		walkStack:  *stack.New[stackFrame](itemLength * 64),
	}
}

// Node is a node of the trie.
type Node struct {
	children [fanout]*Node
}

// IsLeaf returns whether the node is a leaf node.
func (node *Node) IsLeaf() bool {
	for i := 0; i < fanout; i++ {
		if node.children[i] != nil {
			return false
		}
	}

	return true
}

// Walker defines the type of function which can be used to walk the tree's nodes.
type Walker func(node *Node) bool

// IsEmpty returns true if the trie does not store any bitmaps yet.
func (trie *Trie) IsEmpty() bool {
	return trie.root.IsLeaf()
}

// Insert adds the bit sequence defined by the uint64 slice to the trie.
//
// The bit sequence will be traversed starting at the least significant bit.
//
// All input values must be of the size as specified in [New].
func (trie *Trie) Insert(value []uint64) {
	if len(value) != trie.itemLength {
		panic(fmt.Sprintf("Got bitmap of invalid length %d, expected %d", len(value), trie.itemLength))
	}

	cur := trie.root
	for _, val := range value {
		for i := 0; i < 64; i++ {
			mask := uint64(0x01) << i
			bit := (val & mask) >> i
			if bit != 0 && bit != 1 {
				panic(fmt.Sprintf("Bit at index %d had invalid value: %d", i, bit))
			}

			if cur.children[bit] == nil {
				cur.children[bit] = &Node{}
				trie.nodeCount++
			}

			cur = cur.children[bit]
		}
	}
}

// Contains checks whether the trie contains the given item.
func (trie *Trie) Contains(value []uint64) bool {
	if len(value) != trie.itemLength {
		panic(fmt.Sprintf("Got bitmap of invalid length %d, expected %d", len(value), trie.itemLength))
	}

	cur := trie.root
	for _, val := range value {
		for i := 0; i < 64; i++ {
			mask := uint64(0x01) << i
			bit := (val & mask) >> i
			if bit != 0 && bit != 1 {
				panic(fmt.Sprintf("Bit at index %d had invalid value: %d", i, bit))
			}

			if cur.children[bit] == nil {
				return false
			}

			cur = cur.children[bit]
		}
	}

	return true
}

// ContainsSubsetOf checks whether the trie contains any bitmap which is a subset of
// `values`.
//
// A bitmap `A` is a subset of a bitmap `B` if, for every bit of `A` which has value `1`,
// the corresponding bit of `B` also has value `1`. Equivalently if, for every bit of `B`
// which has value `0`, the corresponding bit of `A` also has value `0`.
// Expressed as bitwise operations:
// - A is a subset of B <=> A | B = B
// - A is a subset of B <=> A & B = A.
//
// As an example, `0b001001` is a subset of `0b101011`.
func (trie *Trie) ContainsSubsetOf(value []uint64) bool {
	if len(value) != trie.itemLength {
		panic(fmt.Sprintf("Got bitmap of invalid length %d, expected %d", len(value), trie.itemLength))
	}

	if trie.IsEmpty() {
		return false
	}

	if trie.walkStack.Size() != 0 {
		panic("Tree's stack was not empty")
	}

	// Rather than implementing the tree walk by recursion, we use a custom stack.
	//
	// This prevents recursion overhead for deep trees, and vastly simplifies analysis
	// of CPU profiles.
	trie.walkStack.Push(stackFrame{
		node:  trie.root,
		index: 0,
	})

	for trie.walkStack.Size() > 0 {
		args := trie.walkStack.Pop()

		// If we have reached a leaf node, we found a subset of `value`.
		if args.node.IsLeaf() {
			trie.walkStack.Clear()
			return true
		}

		// Else we'll walk further.
		outerIdx, innerIdx := position(args.index)

		mask := uint64(0x01) << innerIdx
		bit := (value[outerIdx] & mask) >> innerIdx

		// We'll always check the tree along the `0` edge
		if args.node.children[0] != nil {
			trie.walkStack.Push(stackFrame{
				node:  args.node.children[0],
				index: args.index + 1,
			})
		}

		// If the to-be-checked bitmap's current bit is 1, we further check along the `1` edge.
		if bit == 1 {
			if args.node.children[1] != nil {
				trie.walkStack.Push(stackFrame{
					node:  args.node.children[1],
					index: args.index + 1,
				})
			}
		}

	}
	trie.walkStack.Clear()
	return false
}

// ContainsSupersetOf checks whether the trie contains any bitmap which is a superset of
// `values`.
//
// A bitmap `A` is a superset of a bitmap `B` if, for every bit of `B` which has value `1`,
// the corresponding bit of `A` also has value `1`. Equivalently if, for every bit of `A`
// which has value `0`, the corresponding bit of `B` also has value `0`.
// Expressed as bitwise operations:
// - A is a superset of B <=> A | B = A
// - A is a superset of B <=> A & B = B.
//
// As an example, `0b101101` is a superset of `0b001001`.
func (trie *Trie) ContainsSupersetOf(value []uint64) bool {
	if len(value) != trie.itemLength {
		panic(fmt.Sprintf("Got bitmap of invalid length %d, expected %d", len(value), trie.itemLength))
	}

	if trie.IsEmpty() {
		return false
	}

	if trie.walkStack.Size() != 0 {
		panic("Tree's stack was not empty")
	}

	maxDepth := trie.itemLength * 64

	// Rather than implementing the tree walk by recursion, we use a custom stack.
	//
	// This prevents recursion overhead for deep trees, and vastly simplifies analysis
	// of CPU profiles.
	trie.walkStack.Push(stackFrame{
		node:  trie.root,
		index: 0,
		depth: 0,
	})

	for trie.walkStack.Size() > 0 {
		args := trie.walkStack.Pop()

		// If we have reached a leaf node, we found a superset of `value`.
		if args.depth == maxDepth {
			trie.walkStack.Clear()
			return true
		}

		// Else we'll walk further.
		outerIdx, innerIdx := position(args.index)

		mask := uint64(0x01) << innerIdx
		bit := (value[outerIdx] & mask) >> innerIdx

		// We'll always check the tree along the `1` edge
		if args.node.children[1] != nil {
			trie.walkStack.Push(stackFrame{
				node:  args.node.children[1],
				index: args.index + 1,
				depth: args.depth + 1,
			})
		}

		// If the to-be-checked bitmap's current bit is 0, we further check along the `0` edge.
		if bit == 0 {
			if args.node.children[0] != nil {
				trie.walkStack.Push(stackFrame{
					node:  args.node.children[0],
					index: args.index + 1,
					depth: args.depth + 1,
				})
			}
		}

	}

	trie.walkStack.Clear()
	return false
}

// position converts a bitmap's index into an appropriate two-tuple index.
//
// The first return value is the outer index, which is the offset of the appropriate
// uint64 in the slice. The second return value is the inner index, which is the
// offset of the bit within that uint64.
func position(index int) (int, int) {
	outer := index / 64
	inner := index % 64

	return outer, inner
}
