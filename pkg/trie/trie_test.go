package trie

import (
	"fmt"
	"math"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestNew(t *testing.T) {
	trie := New(1)

	assert.NotNil(t, trie.root)
	for _, node := range trie.root.children {
		assert.Nil(t, node)
	}
	assert.Equal(t, 0, trie.nodeCount)
}

func TestInsert(t *testing.T) {
	// Single uint64
	{
		trie := New(1)

		// First item
		fmt.Println("Adding element a")
		a := uint64(0b000101101) // More 0s on the left
		trie.Insert([]uint64{a})

		cur := trie.root
		cur = followOne(t, cur, true)  // 1
		cur = followZero(t, cur, true) // 0
		cur = followOne(t, cur, true)  // 1
		cur = followOne(t, cur, true)  // 1
		cur = followZero(t, cur, true) // 0
		cur = followOne(t, cur, true)  // 1

		for i := 0; i < 64-6; i++ {
			// 64-6=58 most-significant bits are all zero
			cur = followZero(t, cur, true)
		}

		// Now at leaf node
		assertChild(t, cur)

		assert.Equal(t, 64, trie.nodeCount)

		// Second item
		fmt.Println("Adding element b")
		b := uint64(0b000100101) // More 0s on the left
		trie.Insert([]uint64{b})

		cur = trie.root
		cur = followOne(t, cur, true)   // 1
		cur = followZero(t, cur, true)  // 1
		cur = followOne(t, cur, true)   // 0
		cur = followZero(t, cur, false) // 0
		cur = followZero(t, cur, false) // 0
		cur = followOne(t, cur, true)   // 1

		for i := 0; i < 64-6; i++ {
			// 64-6=58 most-significant bits are all zero
			cur = followZero(t, cur, true)
		}

		// Now at leaf node
		assertChild(t, cur)

		// First three are shared, from the fourth on it diverges
		assert.Equal(t, 64+64-3, trie.nodeCount)
	}

	// Three-width elements
	{
		trie := New(3)

		// First item
		a := []uint64{0b01101011, math.MaxUint64, 0}
		trie.Insert(a)

		cur := trie.root
		cur = followOne(t, cur, true)  // 1
		cur = followOne(t, cur, true)  // 1
		cur = followZero(t, cur, true) // 0
		cur = followOne(t, cur, true)  // 1
		cur = followZero(t, cur, true) // 0
		cur = followOne(t, cur, true)  // 1
		cur = followOne(t, cur, true)  // 1

		for i := 0; i < 64-7; i++ {
			// 64-7=57 remaining bits are all zero
			cur = followZero(t, cur, true)
		}

		// Followed by 64 1s
		for i := 0; i < 64; i++ {
			cur = followOne(t, cur, true)
		}

		// Followed by 64 0s
		for i := 0; i < 64; i++ {
			cur = followZero(t, cur, true)
		}

		// Now at leaf node
		assertChild(t, cur)

		// First three are shared, from the fourth on it diverges
		assert.Equal(t, 3*64, trie.nodeCount)
	}
}

func TestContains(t *testing.T) {
	trie := New(1)

	a := []uint64{0b1101101}
	b := []uint64{0b0110011}
	c := []uint64{0b1110110}
	trie.Insert(a)
	trie.Insert(b)
	trie.Insert(c)

	// Elements themselves are contained
	assert.True(t, trie.Contains(a))
	assert.True(t, trie.Contains(b))
	assert.True(t, trie.Contains(c))

	// Not quite a
	assert.False(t, trie.ContainsSupersetOf([]uint64{0b0101001}))
	// Not quite b
	assert.False(t, trie.ContainsSupersetOf([]uint64{0b0010010}))
	// Not quite c
	assert.False(t, trie.ContainsSupersetOf([]uint64{0b0110010}))
	// Not quite all
	assert.False(t, trie.ContainsSupersetOf([]uint64{0}))
	// More than a
	assert.False(t, trie.ContainsSupersetOf([]uint64{0b1111101}))
	// More than b
	assert.False(t, trie.ContainsSupersetOf([]uint64{0b1110011}))
	// More than
	assert.False(t, trie.ContainsSupersetOf([]uint64{0b1110111}))
	// Random element
	assert.False(t, trie.ContainsSupersetOf([]uint64{math.MaxUint64}))
}

func TestContainsSupersetOf(t *testing.T) {
	trie := New(1)

	a := []uint64{0b1101101}
	b := []uint64{0b0110011}
	c := []uint64{0b1110110}
	trie.Insert(a)
	trie.Insert(b)
	trie.Insert(c)

	// x is a superset of itself for every x
	assert.True(t, trie.ContainsSupersetOf(a))
	assert.True(t, trie.ContainsSupersetOf(b))
	assert.True(t, trie.ContainsSupersetOf(c))

	// Subset of a
	assert.True(t, trie.ContainsSupersetOf([]uint64{0b0101001}))

	// Subset of b
	assert.True(t, trie.ContainsSupersetOf([]uint64{0b0010010}))

	// Subset of c
	assert.True(t, trie.ContainsSupersetOf([]uint64{0b0110010}))

	// Subset of all
	assert.True(t, trie.ContainsSupersetOf([]uint64{0}))

	// a with additional bits
	assert.False(t, trie.ContainsSupersetOf([]uint64{0b1111101}))

	// b with additional bits
	assert.False(t, trie.ContainsSupersetOf([]uint64{0b1110011}))

	// c with additional bits
	assert.False(t, trie.ContainsSupersetOf([]uint64{0b1110111}))

	// Subsets of none
	assert.False(t, trie.ContainsSupersetOf([]uint64{math.MaxUint64}))
}

func followZero(t *testing.T, node *Node, exclusive bool) *Node {
	if exclusive {
		assert.Nil(t, node.children[1])
	}

	if !assert.NotNil(t, node.children[0]) {
		assert.FailNow(t, "Unable to follow along zero edge")
	}
	return node.children[0]
}

func followOne(t *testing.T, node *Node, exclusive bool) *Node {
	if exclusive {
		assert.Nil(t, node.children[0])
	}

	if !assert.NotNil(t, node.children[1]) {
		assert.FailNow(t, "Unable to follow along one edge")
	}
	return node.children[1]
}

func assertChild(t *testing.T, node *Node) {
	if !assert.Nil(t, node.children[0]) || !assert.Nil(t, node.children[1]) {
		assert.FailNow(t, "Expected to be at leaf node")
	}
}
