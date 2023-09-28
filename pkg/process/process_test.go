package process

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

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
