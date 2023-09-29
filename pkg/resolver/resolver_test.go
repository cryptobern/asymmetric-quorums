package resolver

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"gitlab.inf.unibe.ch/crypto/2023.asymmetric.consensus/asymmetric-quorums/pkg/failprone/explicit"
	"gitlab.inf.unibe.ch/crypto/2023.asymmetric.consensus/asymmetric-quorums/pkg/failprone/threshold"
	"gitlab.inf.unibe.ch/crypto/2023.asymmetric.consensus/asymmetric-quorums/pkg/process"
	"gitlab.inf.unibe.ch/crypto/2023.asymmetric.consensus/asymmetric-quorums/pkg/set"
)

func TestExpandNoDeepNesting(t *testing.T) {
	p := processes()

	// Only explicit sets
	nested := New(2,
		explicit.New(p[0], p[1], p[2]), // E1
		explicit.New(p[2], p[3], p[4]), // E2
		explicit.New(p[0], p[2], p[5]), // E3
	)

	flat := nested.Expand()
	expected := set.New(explicit.Hasher,
		explicit.New(p[0], p[1], p[2], p[3], p[4]), // E1 x E2
		explicit.New(p[0], p[1], p[2], p[5]),       // E1 x E3
		explicit.New(p[2], p[3], p[4], p[0], p[5]), // E2 x E3
	)
	if assert.Equal(t, 3, flat.Size()) {
		assert.True(t, expected.IsEqual(flat), "Expected %s == %s", expected.String(), flat.String())
	}

	// With threshold failprone sets
	nested = New(2,
		explicit.New(p[0], p[1], p[2]),     // E1
		threshold.New(2, p[2], p[3], p[4]), // T2
		threshold.New(1, p[0], p[2], p[5]), // T3
	)
	flat = nested.Expand()
	expected = set.New(explicit.Hasher,
		explicit.New(p[0], p[1], p[2], p[3]),       // E1 x T2[0, 1]
		explicit.New(p[0], p[1], p[2], p[4]),       // E1 x T2[0, 2]
		explicit.New(p[0], p[1], p[2], p[3], p[4]), // E1 x T2[1, 2]

		explicit.New(p[0], p[1], p[2]),       // E1 x T3[0]; E1 x T3[1]
		explicit.New(p[0], p[1], p[2], p[5]), // E1 x T3[2]

		explicit.New(p[2], p[3], p[0]), // T2[0, 1] x T3[0]
		explicit.New(p[2], p[3]),       // T2[0, 1] x T3[1]
		explicit.New(p[2], p[3], p[5]), // T2[0, 1] x T3[2]

		explicit.New(p[2], p[4], p[0]), // T2[0, 2] x T3[0]
		explicit.New(p[2], p[4]),       // T2[0, 2] x T3[1]
		explicit.New(p[2], p[4], p[5]), // T2[0, 2] x T3[2]

		explicit.New(p[3], p[4], p[0]), // T2[1, 2] x T3[0]
		explicit.New(p[3], p[4], p[2]), // T2[1, 2] x T3[1]
		explicit.New(p[3], p[4], p[5]), // T2[1, 2] x T3[2]
	)
	if assert.Equal(t, 14, flat.Size()) {
		assert.True(t, expected.IsEqual(flat), "Expected %s == %s", expected.String(), flat.String())
	}
}

func processes() []*process.TestProcess {
	out := make([]*process.TestProcess, 10)

	for i := 0; i < len(out); i++ {
		out[i] = &process.TestProcess{ManualID: process.ID(i)}
	}

	return out
}
