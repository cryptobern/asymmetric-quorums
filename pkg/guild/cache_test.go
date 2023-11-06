package guild

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"gitlab.inf.unibe.ch/crypto/2023.asymmetric.consensus/asymmetric-quorums/pkg/process"
)

func TestOverwhelmingAdd(t *testing.T) {
	p := processes()

	overwhelming := NewOverwhelming()
	assert.True(t, overwhelming.overwhelmingTrie.IsEmpty())

	set1 := process.NewSet(p[0], p[1], p[4])
	overwhelming.Add(set1)
	expected := []process.Set{*set1}
	for _, procSet := range expected {
		assert.True(t, overwhelming.overwhelmingTrie.Contains(procSet.Inner().Bitmaps()))
	}

	set2 := process.NewSet(p[2], p[4])
	overwhelming.Add(set2)
	expected = []process.Set{*set1, *set2}
	for _, procSet := range expected {
		assert.True(t, overwhelming.overwhelmingTrie.Contains(procSet.Inner().Bitmaps()))
	}

	// Adding subset of set1 should remove set1
	set3 := process.NewSet(p[0], p[4])
	overwhelming.Add(set3)
	expected = []process.Set{*set2, *set3}
	for _, procSet := range expected {
		assert.True(t, overwhelming.overwhelmingTrie.Contains(procSet.Inner().Bitmaps()))
	}

	set4 := process.NewSet(p[7], p[8], p[9])
	overwhelming.Add(set4)
	expected = []process.Set{*set2, *set3, *set4}
	for _, procSet := range expected {
		assert.True(t, overwhelming.overwhelmingTrie.Contains(procSet.Inner().Bitmaps()))
	}

	// Adding this one should get rid of set2 and set3
	set5 := process.NewSet(p[4])
	overwhelming.Add(set5)
	expected = []process.Set{*set4, *set5}
	for _, procSet := range expected {
		assert.True(t, overwhelming.overwhelmingTrie.Contains(procSet.Inner().Bitmaps()))
	}

}

func TestOverwhelmingPermitsGuild(t *testing.T) {
	p := processes()
	overwhelming := NewOverwhelming()

	set1 := process.NewSet(p[0], p[1])
	set2 := process.NewSet(p[0], p[1], p[4])
	set3 := process.NewSet(p[0], p[1], p[4], p[7])
	set4 := process.NewSet(p[2], p[3])

	// No overwhelming process sets yet
	assert.True(t, overwhelming.PermitsGuild(set1))
	assert.True(t, overwhelming.PermitsGuild(set2))
	assert.True(t, overwhelming.PermitsGuild(set3))
	assert.True(t, overwhelming.PermitsGuild(set4))

	// Adding (0, 1, 4, 7) should only mark that one as overwhelming
	overwhelming.Add(process.NewSet(p[0], p[1], p[4], p[7]))
	assert.True(t, overwhelming.PermitsGuild(set1))
	assert.True(t, overwhelming.PermitsGuild(set2))
	assert.False(t, overwhelming.PermitsGuild(set3))
	assert.True(t, overwhelming.PermitsGuild(set4))

	// Adding (0, 1) should also mark all supersets as overwhelming
	overwhelming.Add(process.NewSet(p[0], p[1]))
	assert.False(t, overwhelming.PermitsGuild(set1))
	assert.False(t, overwhelming.PermitsGuild(set2))
	assert.False(t, overwhelming.PermitsGuild(set3))
	assert.True(t, overwhelming.PermitsGuild(set4))
}

func processes() []process.Process {
	return []process.Process{
		&process.TestProcess{ManualID: 0},
		&process.TestProcess{ManualID: 1},
		&process.TestProcess{ManualID: 2},
		&process.TestProcess{ManualID: 3},
		&process.TestProcess{ManualID: 4},
		&process.TestProcess{ManualID: 5},
		&process.TestProcess{ManualID: 6},
		&process.TestProcess{ManualID: 7},
		&process.TestProcess{ManualID: 8},
		&process.TestProcess{ManualID: 9},
	}
}

func checkProcessSetSlicesMatch(t *testing.T, expected, other []process.Set) {
	assert.Len(t, other, len(expected), "Expected set to consist of %d items, but did of %d", len(expected), len(other))

	for _, p1 := range expected {
		foundMatching := false
		for _, p2 := range other {
			if p1.IsEqual(&p2) {
				foundMatching = true
				break
			}

		}
		assert.True(t, foundMatching, "Expected to find set matching %s but did not", p1.String())
	}
}
