package process

import (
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
	assert.False(t, set.IsFrozen())
	assert.True(t, set.Contains(procs[1]))
	assert.False(t, set.Contains(&TestProcess{ManualID: 27}))
}

func TestNewFrozenSet(t *testing.T) {
	procs := []Process{
		&TestProcess{ManualID: 10},
		&TestProcess{ManualID: 15},
	}
	set := NewFrozenSet(procs...)

	assert.Equal(t, 2, set.Size())
	assert.True(t, set.IsFrozen())
	assert.True(t, set.Contains(procs[1]))
	assert.False(t, set.Contains(&TestProcess{ManualID: 27}))
}
