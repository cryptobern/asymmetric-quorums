package explicit

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"gitlab.inf.unibe.ch/crypto/2023.asymmetric.consensus/asymmetric-quorums/pkg/process"
)

func TestNewSet(t *testing.T) {
	proc1 := &process.TestProcess{ManualID: 1}
	proc2 := &process.TestProcess{ManualID: 42}
	proc3 := &process.TestProcess{ManualID: 27}
	failProne1 := New(proc1, proc2)
	failProne2 := New(proc1, proc3)
	failProne3 := New(proc1, proc2, proc3)

	set := NewSet(failProne1, failProne2)

	assert.Equal(t, 2, set.Size())
	assert.True(t, set.Contains(failProne1))
	assert.True(t, set.Contains(failProne2))
	assert.False(t, set.Contains(failProne3))
}

func TestHasherInternals(t *testing.T) {
	// hashFn := fnv.New64()

	// proc1 := &process.TestProcess{ManualID: 1}
	// proc2 := &process.TestProcess{ManualID: 42}
	// failProne := New(proc1, proc2)

	// buf := []byte{'f', 'a', 'x', 'p', 0x02}
	// // TODO leftoff
	// buf = append(buf, 'p', 'r', 'o', 'c', 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00)

	// assert.True(t, false)
}

func TestHasher(t *testing.T) {
	// assert.True(t, false)
}

func TestNew(t *testing.T) {
	proc1 := &process.TestProcess{ManualID: 1}
	proc2 := &process.TestProcess{ManualID: 42}

	failProne := New(proc1, proc2)

	proc1Other := &process.TestProcess{ManualID: 1}
	proc2Other := &process.TestProcess{ManualID: 42}

	expectedProcesses := []process.Process{
		proc1Other,
		proc2Other,
	}

	assert.ElementsMatch(t, expectedProcesses, failProne.processes.Items())
}

func TestProcessSet(t *testing.T) {
	proc1 := &process.TestProcess{ManualID: 1}
	proc2 := &process.TestProcess{ManualID: 42}
	failProne := New(proc1, proc2)

	processSet := failProne.ProcessSet()

	assert.True(t, (&processSet).IsEqual(process.NewSet(proc1, proc2)))
}

func TestCanHandle(t *testing.T) {
	proc1, proc2, proc3, proc4 := process.TestProcess{ManualID: 1}, process.TestProcess{ManualID: 2}, process.TestProcess{ManualID: 3}, process.TestProcess{ManualID: 4}
	failProne := New(&proc1, &proc2, &proc3)

	// Subset of failprone set
	assert.True(t, failProne.CanHandle(process.NewSet(&proc1, &proc2)))

	// Equal to failprone set
	assert.True(t, failProne.CanHandle(process.NewSet(&proc1, &proc2, &proc3)))

	// Subset of quorum with added unrelated processes
	assert.False(t, failProne.CanHandle(process.NewSet(&proc1, &proc2, &proc4)))

	// Superset of quorum
	assert.False(t, failProne.CanHandle(process.NewSet(&proc1, &proc2, &proc3, &proc4)))
}

func TestExpand(t *testing.T) {
	p1, p2, p3 := process.TestProcess{ManualID: 1}, process.TestProcess{ManualID: 2}, process.TestProcess{ManualID: 3}
	failProne := New(&p1, &p2, &p3)

	set := failProne.Expand()
	assert.Equal(t, 1, set.Size())
	assert.ElementsMatch(t, []Explicit{failProne}, set.Items())
}

func TestString(t *testing.T) {
	proc1 := &process.TestProcess{ManualID: 1}
	proc2 := &process.TestProcess{ManualID: 42}
	proc3 := &process.TestProcess{ManualID: 17}
	proc4 := &process.TestProcess{ManualID: 100}

	failProne := New(proc1, proc2, proc3, proc4)
	assert.Equal(t, "All of: {1, 17, 42, 100}", failProne.String())
}
