package threshold

import (
	"encoding/binary"
	"hash/fnv"
	"testing"

	"github.com/stretchr/testify/assert"
	"gitlab.inf.unibe.ch/crypto/2023.asymmetric.consensus/asymmetric-quorums/pkg/failprone/explicit"
	"gitlab.inf.unibe.ch/crypto/2023.asymmetric.consensus/asymmetric-quorums/pkg/process"
	"gitlab.inf.unibe.ch/crypto/2023.asymmetric.consensus/asymmetric-quorums/pkg/set"
)

func checkedNew(t *testing.T, anyOf int, processes ...process.Process) Threshold {
	failProne, err := New(anyOf, processes...)
	assert.NoError(t, err)
	return failProne
}

func TestHasher(t *testing.T) {
	procs := processes()

	quo1 := checkedNew(t, 2, procs[0], procs[1])
	quo2 := checkedNew(t, 2, procs[0], procs[2])

	assert.Equal(t, Hasher(quo1, fnv.New64()), Hasher(checkedNew(t, 2, procs[0], procs[1]), fnv.New64()))
	assert.Equal(t, Hasher(quo2, fnv.New64()), Hasher(quo2, fnv.New64()))
	assert.NotEqual(t, Hasher(quo1, fnv.New64()), Hasher(quo2, fnv.New64()))
}

func TestHasherInternals(t *testing.T) {
	// Will only use one process so I don't have to worry about the order of their hashes.
	// That behaviour is tested by the set hasher's unit tests anyway.
	proc1 := &process.TestProcess{ManualID: 1}
	failProne := checkedNew(t, 1, proc1)

	hashFn := fnv.New64()

	hashFn.Write([]byte{
		'f', 'a', 'i', 'l', 't', 'h', 'r', 'e',
		0x01, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, // anyOf parameter
	})

	buf := make([]byte, 8)
	binary.LittleEndian.PutUint64(buf, set.Hasher(*failProne.processes, fnv.New64()))
	hashFn.Write(buf)

	assert.Equal(t, hashFn.Sum64(), Hasher(failProne, fnv.New64()))
}

func TestNewSet(t *testing.T) {
	proc1 := &process.TestProcess{ManualID: 1}
	proc2 := &process.TestProcess{ManualID: 42}
	proc3 := &process.TestProcess{ManualID: 27}
	failProne1 := checkedNew(t, 2, proc1, proc2)
	failProne2 := checkedNew(t, 2, proc1, proc3)
	failProne3 := checkedNew(t, 2, proc1, proc2, proc3)

	set := NewSet(failProne1, failProne2)

	assert.Equal(t, 2, set.Size())
	assert.True(t, set.Contains(failProne1))
	assert.True(t, set.Contains(failProne2))
	assert.False(t, set.Contains(failProne3))
}

func TestNew(t *testing.T) {
	procs := processes()
	failProne := checkedNew(t, 2, procs[0], procs[1], procs[4])

	expectedProcesses := []process.Process{
		&process.TestProcess{ManualID: 0},
		&process.TestProcess{ManualID: 1},
		&process.TestProcess{ManualID: 4},
	}

	assert.ElementsMatch(t, expectedProcesses, failProne.processes.Items())
}

func TestNewWithTooFewElements(t *testing.T) {
	procs := processes()
	_, err := New(4, procs[0], procs[1], procs[4])
	assert.Error(t, err)
}

func TestCanHandle(t *testing.T) {
	procs := processes()
	failProne := checkedNew(t, 2, procs[0], procs[1], procs[4], procs[5])

	// {0}, 1-subset of failprone set
	assert.True(t, failProne.CanHandle(process.NewSet(procs[0])))

	// {1, 4}, 2-subset of failprone set
	assert.True(t, failProne.CanHandle(process.NewSet(procs[1], procs[4])))

	// {0, 1, 4}, subset but too large
	assert.False(t, failProne.CanHandle(process.NewSet(procs[0], procs[1], procs[4])))

	// {0, 1, 4, 5}, equal to set
	assert.False(t, failProne.CanHandle(process.NewSet(procs[0], procs[1], procs[4], procs[5])))

	// {1, 4, 2}, 2-subset of failprone set but contains outside process
	assert.False(t, failProne.CanHandle(process.NewSet(procs[1], procs[4], procs[2])))

	// {2, 3}, 2-subset of outside processes
	assert.False(t, failProne.CanHandle(process.NewSet(procs[1], procs[4], procs[2])))

}

func TestExpand(t *testing.T) {
	procs := processes()

	failProne := checkedNew(t, 2, procs[0], procs[1], procs[2], procs[3])
	expected := explicit.NewSet(
		explicit.New(procs[0], procs[1]),
		explicit.New(procs[0], procs[2]),
		explicit.New(procs[0], procs[3]),

		explicit.New(procs[1], procs[2]),
		explicit.New(procs[1], procs[3]),

		explicit.New(procs[2], procs[3]),
	)
	expanded := failProne.Expand()
	assert.Equal(t, 6, expanded.Size()) // \binom{4}{2}
	assert.True(t, expected.IsEqual(expanded), "Expected\n%s\n==\n%s", expected.String(), expanded.String())

	failProne = checkedNew(t, 3, procs[1], procs[2], procs[3], procs[4], procs[5])
	expected = explicit.NewSet(
		explicit.New(procs[1], procs[2], procs[3]),
		explicit.New(procs[1], procs[2], procs[4]),
		explicit.New(procs[1], procs[2], procs[5]),

		explicit.New(procs[1], procs[3], procs[4]),
		explicit.New(procs[1], procs[3], procs[5]),

		explicit.New(procs[1], procs[4], procs[5]),

		explicit.New(procs[2], procs[3], procs[4]),
		explicit.New(procs[2], procs[3], procs[5]),

		explicit.New(procs[2], procs[4], procs[5]),

		explicit.New(procs[3], procs[4], procs[5]),
	)
	expanded = failProne.Expand()
	assert.Equal(t, 10, expanded.Size()) // \binom{5}{3}
	assert.True(t, expected.IsEqual(expanded), "Expected\n%s\n==\n%s", expected.String(), expanded.String())
}

func TestExpandPanicsIfTooManyChoices(t *testing.T) {
	processes := make([]process.Process, 128)
	// binom(2^7, 2^4) > 2**64
	for i := 0; i < 128; i++ {
		processes[i] = &process.TestProcess{ManualID: process.ID(i)}
	}
	failProne := checkedNew(t, 16, processes...)

	assert.Panics(t, func() {
		failProne.Expand()
	})
}

func TestString(t *testing.T) {
	proc1 := &process.TestProcess{ManualID: 1}
	proc2 := &process.TestProcess{ManualID: 42}
	proc3 := &process.TestProcess{ManualID: 17}
	proc4 := &process.TestProcess{ManualID: 100}

	failProne := checkedNew(t, 2, proc1, proc2, proc3, proc4)
	assert.Equal(t, "Threshold[2]{1, 17, 42, 100}", failProne.String())
}

func TestHash(t *testing.T) {
	proc1, proc2, proc3 := process.TestProcess{ManualID: 1}, process.TestProcess{ManualID: 2}, process.TestProcess{ManualID: 3}
	failProne := checkedNew(t, 2, &proc1, &proc2, &proc3)

	assert.Equal(t, Hasher(failProne, fnv.New64()), failProne.Hash(fnv.New64()))
}

func TestEqual(t *testing.T) {
	p := processes()
	selector1 := checkedNew(t,
		2,
		p[0], p[1], p[2],
	)

	// Equal
	{
		selector2 := checkedNew(t,
			2,
			p[0], p[1], p[2],
		)

		assert.True(t, selector1.Equal(&selector2), "Expected %s to be equal to %s", selector1, selector2)
		assert.True(t, selector2.Equal(&selector1), "Expected %s to be equal to %s", selector2, selector1)
	}

	// Different anyOf
	{
		selector2 := checkedNew(t,
			1,
			p[0], p[1], p[2],
		)

		assert.False(t, selector1.Equal(&selector2), "Expected %s to not be equal to %s", selector1, selector2)
		assert.False(t, selector2.Equal(&selector1), "Expected %s to not be equal to %s", selector2, selector1)
	}

	// Different inner sets
	{
		selector2 := checkedNew(t,
			2,
			p[0], p[1], p[2], p[3],
		)

		assert.False(t, selector1.Equal(&selector2), "Expected %s to not be equal to %s", selector1, selector2)
		assert.False(t, selector2.Equal(&selector1), "Expected %s to not be equal to %s", selector2, selector1)
	}

}

func processes() []process.Process {
	return []process.Process{
		&process.TestProcess{ManualID: 0},
		&process.TestProcess{ManualID: 1},
		&process.TestProcess{ManualID: 2},
		&process.TestProcess{ManualID: 3},
		&process.TestProcess{ManualID: 4},
		&process.TestProcess{ManualID: 5},
	}
}
