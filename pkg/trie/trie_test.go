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

func TestIsEmpty(t *testing.T) {
	trie := New(1)
	assert.True(t, trie.IsEmpty())

	trie.Insert([]uint64{1})
	assert.False(t, trie.IsEmpty())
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
	assert.False(t, trie.Contains([]uint64{0b0101001}))
	// Not quite b
	assert.False(t, trie.Contains([]uint64{0b0010010}))
	// Not quite c
	assert.False(t, trie.Contains([]uint64{0b0110010}))
	// Not quite all
	assert.False(t, trie.Contains([]uint64{0}))
	// More than a
	assert.False(t, trie.Contains([]uint64{0b1111101}))
	// More than b
	assert.False(t, trie.Contains([]uint64{0b1110011}))
	// More than
	assert.False(t, trie.Contains([]uint64{0b1110111}))
	// Random element
	assert.False(t, trie.Contains([]uint64{math.MaxUint64}))
}

func TestContainsSupersetOf(t *testing.T) {
	trie := New(1)

	// Shouldn't contain any supersets if the trie is empty
	assert.False(t, trie.ContainsSupersetOf([]uint64{0}))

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

	// c, but the last (least-significant) bit prevents it from being a subset
	assert.False(t, trie.ContainsSupersetOf([]uint64{0b1110111}))

	// c, but the first (most-significant) bit prevents it from being a subset
	assert.False(t, trie.ContainsSupersetOf([]uint64{0b1110110 | (1 << 63)}))

	// Subsets of none
	assert.False(t, trie.ContainsSupersetOf([]uint64{math.MaxUint64}))
}

func FuzzContainsSupersetOf(f *testing.F) {
	// 128 randomly-chosen 64-bit integers
	input := []uint64{15496322593302759013, 2263095960471627340, 13844624382743744446, 11849290167678548373, 15625965097639791853, 11224214687013657848, 46747000525186481, 18345154370864211453, 13834844321831886489, 4852879637876719193, 6347307429819734762, 8499862984910685907, 9494704612463614410, 10136502103138993005, 2997383922216873643, 3321143292449836052, 5303884425244340068, 16756513781531182388, 10019663768869930277, 14207931907938857640, 9489673193311943204, 6322861995861546729, 7210239820217294290, 5060136823394653845, 16531680541125916966, 14296252163126383860, 16962303800963384128, 9608621841791820479, 4051729591228210217, 12484792767065250321, 17135681301666131008, 9661031863563578072, 9869604343609404208, 12051806893732606265, 6607045797336616787, 6392887875382876090, 5048066007367974212, 13492973428088062524, 12158773671909732218, 7623688149782843494, 4591819545886683453, 7251387232466401377, 11778117693397194262, 2329100508804367561, 7321554131837355754, 5014270326766323992, 12722880770023700575, 1565054743151659824, 4180452821458961173, 10963770902096066151, 9630408463077636941, 8003201930061453613, 9751202022435994576, 11115043484808364013, 5321988194923361268, 16645479753160896364, 12954518866210889851, 167420110735597217, 88884176318168444, 15014321071113826422, 3015293530180739297, 18323371162110096206, 6006120234091384078, 15679534434611649776, 9509333491495532524, 7439286190139356223, 7210646923286838490, 303029859290471137, 14362443939475809162, 13834977487738274707, 13437175224648024747, 16195359141313236021, 15645868674128906802, 11731547922784355072, 6987425229566445557, 17301730293560599841, 465862879720277824, 16817407446144246082, 14769909560828693384, 13105919639748976463, 7110929539069413400, 17741765862519551668, 14775175354865018909, 1077544173868868662, 2061549885069799838, 5577980324949858860, 3957737225894364012, 7404599211694849820, 12902697842533663921, 11283314015619853800, 2129033290344296814, 15906028613813291282, 9877854953972550388, 17598694669274888271, 16039218297524350956, 9566385311283202528, 1054739565983100297, 1920716346240102380, 4255353714537842443, 8943009140804189397, 7622758615649826516, 350488087750421107, 18360586822656762430, 254112773141023366, 16053084351041402290, 529149465935885565, 13279802989732467937, 8826552157565517223, 13939247986535509491, 16180224678321852482, 10187246432619035598, 2756046511139892185, 10923403096490693023, 16458202296298988539, 16794893281074272141, 3019213437030021984, 2033290693117209860, 7331918869284177120, 12071889725943121036, 12349427639531883658, 12224887209656608242, 2179762849504136095, 8899664638464738287, 10458502463349201952, 11082160473243200241, 17317637746660960330, 10511295000761183525, 8791358857752952010}

	trie := New(1)
	for _, val := range input {
		trie.Insert([]uint64{val})
	}

	f.Add(uint64(0))
	f.Add(uint64(math.MaxUint64))
	f.Add(uint64(424242))
	f.Add(uint64(123015901533123))
	// most-significant bit differs from contained element
	f.Add(uint64(15496322593302759013 | (1 << 63)))
	// least-significant bit differs from contained element
	f.Add(uint64(2263095960471627340 | 1))

	f.Fuzz(func(t *testing.T, value uint64) {
		// Expected output: True if, for any x in trie's stored items, x|value == x
		expected := false
		for _, storedValue := range input {
			if storedValue|value == storedValue {
				expected = true
			}
		}

		actual := trie.ContainsSupersetOf([]uint64{value})

		if expected != actual {
			t.Errorf("Mismatching contains-superset-of result for value %d. Expected: %v. Actual: %v", value, expected, actual)
		}
	})
}

func TestContainsSubsetOf(t *testing.T) {
	trie := New(1)

	// Shouldn't contain any subsets if the trie is empty
	assert.False(t, trie.ContainsSubsetOf([]uint64{0}))

	a := []uint64{0b1101101}
	b := []uint64{0b0110011}
	c := []uint64{0b1110110}
	trie.Insert(a)
	trie.Insert(b)
	trie.Insert(c)

	// x is a subste of itself for every x
	assert.True(t, trie.ContainsSubsetOf(a))
	assert.True(t, trie.ContainsSubsetOf(b))
	assert.True(t, trie.ContainsSubsetOf(c))

	// Superset of a
	assert.False(t, trie.ContainsSubsetOf([]uint64{0b0101001}))

	// Superset of b
	assert.False(t, trie.ContainsSubsetOf([]uint64{0b0010010}))

	// b but least-significant bit prevents there from being a subset
	assert.False(t, trie.ContainsSubsetOf([]uint64{0b0110010}))

	// Superset of c
	assert.False(t, trie.ContainsSubsetOf([]uint64{0b0110010}))

	// Superset of all
	assert.False(t, trie.ContainsSubsetOf([]uint64{0}))

	// a with additional bits
	assert.True(t, trie.ContainsSubsetOf([]uint64{0b1111101}))

	// b with additional bits
	assert.True(t, trie.ContainsSubsetOf([]uint64{0b1110011}))

	// c with additional bits
	assert.True(t, trie.ContainsSubsetOf([]uint64{0b1110111}))

	// Subsets of none
	assert.True(t, trie.ContainsSubsetOf([]uint64{math.MaxUint64}))
}

func FuzzContainsSubsetOf(f *testing.F) {
	// 128 randomly-chosen 64-bit integers
	input := []uint64{15496322593302759013, 2263095960471627340, 13844624382743744446, 11849290167678548373, 15625965097639791853, 11224214687013657848, 46747000525186481, 18345154370864211453, 13834844321831886489, 4852879637876719193, 6347307429819734762, 8499862984910685907, 9494704612463614410, 10136502103138993005, 2997383922216873643, 3321143292449836052, 5303884425244340068, 16756513781531182388, 10019663768869930277, 14207931907938857640, 9489673193311943204, 6322861995861546729, 7210239820217294290, 5060136823394653845, 16531680541125916966, 14296252163126383860, 16962303800963384128, 9608621841791820479, 4051729591228210217, 12484792767065250321, 17135681301666131008, 9661031863563578072, 9869604343609404208, 12051806893732606265, 6607045797336616787, 6392887875382876090, 5048066007367974212, 13492973428088062524, 12158773671909732218, 7623688149782843494, 4591819545886683453, 7251387232466401377, 11778117693397194262, 2329100508804367561, 7321554131837355754, 5014270326766323992, 12722880770023700575, 1565054743151659824, 4180452821458961173, 10963770902096066151, 9630408463077636941, 8003201930061453613, 9751202022435994576, 11115043484808364013, 5321988194923361268, 16645479753160896364, 12954518866210889851, 167420110735597217, 88884176318168444, 15014321071113826422, 3015293530180739297, 18323371162110096206, 6006120234091384078, 15679534434611649776, 9509333491495532524, 7439286190139356223, 7210646923286838490, 303029859290471137, 14362443939475809162, 13834977487738274707, 13437175224648024747, 16195359141313236021, 15645868674128906802, 11731547922784355072, 6987425229566445557, 17301730293560599841, 465862879720277824, 16817407446144246082, 14769909560828693384, 13105919639748976463, 7110929539069413400, 17741765862519551668, 14775175354865018909, 1077544173868868662, 2061549885069799838, 5577980324949858860, 3957737225894364012, 7404599211694849820, 12902697842533663921, 11283314015619853800, 2129033290344296814, 15906028613813291282, 9877854953972550388, 17598694669274888271, 16039218297524350956, 9566385311283202528, 1054739565983100297, 1920716346240102380, 4255353714537842443, 8943009140804189397, 7622758615649826516, 350488087750421107, 18360586822656762430, 254112773141023366, 16053084351041402290, 529149465935885565, 13279802989732467937, 8826552157565517223, 13939247986535509491, 16180224678321852482, 10187246432619035598, 2756046511139892185, 10923403096490693023, 16458202296298988539, 16794893281074272141, 3019213437030021984, 2033290693117209860, 7331918869284177120, 12071889725943121036, 12349427639531883658, 12224887209656608242, 2179762849504136095, 8899664638464738287, 10458502463349201952, 11082160473243200241, 17317637746660960330, 10511295000761183525, 8791358857752952010}

	trie := New(1)
	for _, val := range input {
		trie.Insert([]uint64{val})
	}

	f.Add(uint64(0))
	f.Add(uint64(math.MaxUint64))
	f.Add(uint64(424242))
	f.Add(uint64(123015901533123))

	f.Fuzz(func(t *testing.T, value uint64) {
		// Expected output: True if, for any x in trie's stored items, x|value == x
		expected := false
		for _, storedValue := range input {
			if storedValue|value == value {
				expected = true
			}
		}

		actual := trie.ContainsSubsetOf([]uint64{value})

		if expected != actual {
			t.Errorf("Mismatching contains-subset-of result for value %d. Expected: %v. Actual: %v", value, expected, actual)
		}
	})
}

func TestPosition(t *testing.T) {
	outer, inner := position(0)
	assert.Equal(t, 0, outer)
	assert.Equal(t, 0, inner)

	outer, inner = position(1)
	assert.Equal(t, 0, outer)
	assert.Equal(t, 1, inner)

	outer, inner = position(63)
	assert.Equal(t, 0, outer)
	assert.Equal(t, 63, inner)

	outer, inner = position(64)
	assert.Equal(t, 1, outer)
	assert.Equal(t, 0, inner)

	outer, inner = position(127)
	assert.Equal(t, 1, outer)
	assert.Equal(t, 63, inner)

	outer, inner = position(1740)
	assert.Equal(t, 27, outer)
	assert.Equal(t, 12, inner)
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
