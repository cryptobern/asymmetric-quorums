package process

import (
	"hash/fnv"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestNewSet(t *testing.T) {
	procs := []Process{
		&TestProcess{ManualID: 10},
		&TestProcess{ManualID: 15},
	}
	set := NewSet(procs...)

	assert.Equal(t, 2, set.Size())
	assert.True(t, set.Contains(procs[1]))
	assert.False(t, set.Contains(&TestProcess{ManualID: 27}))
}

func TestHasherInternals(t *testing.T) {
	hashFn := fnv.New64()

	proc := &TestProcess{ManualID: 10}
	hashFn.Reset()
	buf := []byte{'p', 'r', 'o', 'c', 'e', 's', 's', '.', 0x0A, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00}
	hashFn.Write(buf)
	assert.Equal(t, hashFn.Sum64(), Hasher(proc, fnv.New64()))

	proc = &TestProcess{ManualID: 65534}
	hashFn.Reset()
	buf = []byte{'p', 'r', 'o', 'c', 'e', 's', 's', '.', 0xFE, 0xFF, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00}
	hashFn.Write(buf)
	assert.Equal(t, hashFn.Sum64(), Hasher(proc, fnv.New64()))
}

func TestHasher(t *testing.T) {
	proc1 := &TestProcess{ManualID: 10}
	proc2 := &TestProcess{ManualID: 65534}

	assert.Equal(t, Hasher(proc1, fnv.New64()), Hasher(proc1, fnv.New64()))
	assert.Equal(t, Hasher(proc2, fnv.New64()), Hasher(&TestProcess{ManualID: 65534}, fnv.New64()))
	assert.NotEqual(t, Hasher(proc1, fnv.New64()), Hasher(proc2, fnv.New64()))
}

func TestSorted(t *testing.T) {
	procs := []Process{
		&TestProcess{ManualID: 99},   // 0
		&TestProcess{ManualID: 5},    // 1
		&TestProcess{ManualID: 1},    // 2
		&TestProcess{ManualID: 100},  // 3
		&TestProcess{ManualID: 10},   // 4
		&TestProcess{ManualID: 57},   // 5
		&TestProcess{ManualID: 20},   // 6
		&TestProcess{ManualID: 1582}, // 7
	}

	expected := []Process{procs[2], procs[1], procs[4], procs[6], procs[5], procs[0], procs[3], procs[7]}
	assert.Equal(t, expected, Sorted(procs))

}

func TestSortedIDs(t *testing.T) {
	procs := []Process{
		&TestProcess{ManualID: 99},
		&TestProcess{ManualID: 5},
		&TestProcess{ManualID: 1},
		&TestProcess{ManualID: 100},
		&TestProcess{ManualID: 10},
		&TestProcess{ManualID: 57},
		&TestProcess{ManualID: 20},
		&TestProcess{ManualID: 1582},
	}

	expected := []ID{1, 5, 10, 20, 57, 99, 100, 1582}
	assert.Equal(t, expected, SortedIDs(procs))
}

func TestSortedStringIDs(t *testing.T) {
	procs := []Process{
		&TestProcess{ManualID: 99},
		&TestProcess{ManualID: 5},
		&TestProcess{ManualID: 1},
		&TestProcess{ManualID: 100},
		&TestProcess{ManualID: 10},
		&TestProcess{ManualID: 57},
		&TestProcess{ManualID: 20},
		&TestProcess{ManualID: 1582},
	}

	expected := []string{"1", "5", "10", "20", "57", "99", "100", "1582"}
	assert.Equal(t, expected, SortedStringIDs(procs))
}

func TestString(t *testing.T) {
	proc1 := &TestProcess{ManualID: 10}
	proc2 := &TestProcess{ManualID: 65534}

	assert.Equal(t, "10", proc1.String())
	assert.Equal(t, "65534", proc2.String())
}
