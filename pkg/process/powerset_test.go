package process

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"gitlab.inf.unibe.ch/crypto/2023.asymmetric.consensus/asymmetric-quorums/pkg/set"
)

func TestWalkPowersetTree(t *testing.T) {
	// Full powerset over three elements
	{
		p := processes(3)

		expected := set.NewGeneric[Set](SetHasher)
		expected.Add(*NewSet())                    // {}
		expected.Add(*NewSet(&p[0]))               // {1}
		expected.Add(*NewSet(&p[1]))               // {2}
		expected.Add(*NewSet(&p[2]))               // {3}
		expected.Add(*NewSet(&p[0], &p[1]))        // {1, 2}
		expected.Add(*NewSet(&p[0], &p[2]))        // {1, 3}
		expected.Add(*NewSet(&p[1], &p[2]))        // {2, 3}
		expected.Add(*NewSet(&p[0], &p[1], &p[2])) // {1, 2, 3}

		out := set.NewGeneric[Set](SetHasher)
		collector := func(subset *Set, depth uint) bool {
			out.Add(*subset)

			return true
		}
		WalkPowersetTree(3, collector)

		assert.True(t, out.IsEqual(expected), "Expected %s, got %s", expected.String(), out.String())
	}

	// Skip subtree below {0}
	{
		p := processes(4)

		expected := set.NewGeneric[Set](SetHasher)
		expected.Add(*NewSet())                    // {}
		expected.Add(*NewSet(&p[0]))               // {1}
		expected.Add(*NewSet(&p[1]))               // {2}
		expected.Add(*NewSet(&p[2]))               // {3}
		expected.Add(*NewSet(&p[3]))               // {4}
		expected.Add(*NewSet(&p[1], &p[2]))        // {2, 3}
		expected.Add(*NewSet(&p[1], &p[3]))        // {2, 4}
		expected.Add(*NewSet(&p[2], &p[3]))        // {3, 4}
		expected.Add(*NewSet(&p[1], &p[2], &p[3])) // {2, 3, 4}

		out := set.NewGeneric[Set](SetHasher)
		collector := func(subset *Set, depth uint) bool {
			out.Add(*subset)

			if subset.Size() == 1 && subset.Contains(&p[0]) {
				return false
			}

			return true
		}
		WalkPowersetTree(4, collector)

		assert.True(t, out.IsEqual(expected), "Expected %s, got %s", expected.String(), out.String())
	}

	// Skip everything except root node
	{
		expected := set.NewGeneric[Set](SetHasher)
		expected.Add(*NewSet()) // {}

		out := set.NewGeneric[Set](SetHasher)
		collector := func(subset *Set, depth uint) bool {
			out.Add(*subset)

			return false
		}
		WalkPowersetTree(5, collector)

		assert.True(t, out.IsEqual(expected), "Expected %s, got %s", expected.String(), out.String())
	}
}

func processes(n int) []TestProcess {
	out := make([]TestProcess, 0, n)

	for i := 0; i < n; i++ {
		out = append(out, TestProcess{ManualID: ID(i + 1)})
	}

	return out
}
