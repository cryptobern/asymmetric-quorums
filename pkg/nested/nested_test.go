package nested

import (
	"hash/fnv"
	"testing"

	"github.com/stretchr/testify/assert"
	"gitlab.inf.unibe.ch/crypto/2023.asymmetric.consensus/asymmetric-quorums/pkg/failprone/explicit"
	"gitlab.inf.unibe.ch/crypto/2023.asymmetric.consensus/asymmetric-quorums/pkg/failprone/threshold"
	"gitlab.inf.unibe.ch/crypto/2023.asymmetric.consensus/asymmetric-quorums/pkg/process"
)

func checkedNew(t *testing.T, anyOf int, inner ...Expandable) *Nested {
	nested, err := New(anyOf, inner...)
	assert.NoError(t, err)
	return nested
}

func TestNew(t *testing.T) {
	p := processes()

	nested, err := New(2,
		explicit.New(p[0], p[1], p[2]), // E1
		explicit.New(p[2], p[3], p[4]), // E2
		explicit.New(p[0], p[2], p[5]), // E3
	)
	assert.NoError(t, err)
	assert.Equal(t, 3, nested.inner.Size())

	nested, err = New(3,
		explicit.New(p[0], p[1], p[2]), // E1
		explicit.New(p[2], p[3], p[4]), // E2
		explicit.New(p[0], p[2], p[5]), // E3
	)
	assert.NoError(t, err)
	assert.Equal(t, 3, nested.inner.Size())

	_, err = New(4,
		explicit.New(p[0], p[1], p[2]), // E1
		explicit.New(p[2], p[3], p[4]), // E2
		explicit.New(p[0], p[2], p[5]), // E3
	)
	assert.Error(t, err)
}

func TestExpandExplicitSets(t *testing.T) {
	p := processes()

	nested := checkedNew(t,
		2,
		explicit.New(p[0], p[1], p[2]), // E1
		explicit.New(p[2], p[3], p[4]), // E2
		explicit.New(p[0], p[2], p[5]), // E3
	)

	flat := nested.Expand()
	expected := explicit.NewSet(
		explicit.New(p[0], p[1], p[2], p[3], p[4]), // E1 x E2
		explicit.New(p[0], p[1], p[2], p[5]),       // E1 x E3
		explicit.New(p[2], p[3], p[4], p[0], p[5]), // E2 x E3
	)
	if assert.Equal(t, 3, flat.Size()) {
		assert.True(t, expected.IsEqual(flat), "Expected %s == %s", expected.String(), flat.String())
	}
}

func TestExpandThresholdSets(t *testing.T) {
	p := processes()

	t2, err := threshold.New(2, p[2], p[3], p[4])
	assert.NoError(t, err)
	t3, err := threshold.New(1, p[0], p[2], p[5])
	assert.NoError(t, err)
	nested := checkedNew(t,
		2,
		explicit.New(p[0], p[1], p[2]), // E1
		t2,
		t3,
	)

	flat := nested.Expand()
	expected := explicit.NewSet(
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

func TestExpandNested(t *testing.T) {
	p := processes()

	// For ease of testing we reuse the two test-cases from above as sub-components
	// (i.e. nested) of a nested one.

	// This one's EXY comments are offset by 10, to differentiate them from the ones below.
	nestedA := checkedNew(t,
		2,
		explicit.New(p[0], p[1], p[2]), // E11
		explicit.New(p[2], p[3], p[4]), // E12
		explicit.New(p[0], p[2], p[5]), // E13
	)
	//expectedA := explicit.NewSet(
	//	explicit.New(p[0], p[1], p[2], p[3], p[4]), // E11 x E12
	//	explicit.New(p[0], p[1], p[2], p[5]),       // E11 x E13
	//	explicit.New(p[0], p[2], p[3], p[4], p[5]), // E12 x E13
	//)

	t2, err := threshold.New(2, p[2], p[3], p[4])
	assert.NoError(t, err)
	t3, err := threshold.New(1, p[0], p[2], p[5])
	assert.NoError(t, err)
	nestedB := checkedNew(t,
		2,
		explicit.New(p[0], p[1], p[2]), // E1
		t2,                             // T2
		t3,                             // T3
	)
	//expectedB := explicit.NewSet(
	//	explicit.New(p[0], p[1], p[2], p[3]),       // E1 x T2[0, 1]
	//	explicit.New(p[0], p[1], p[2], p[4]),       // E1 x T2[0, 2]
	//	explicit.New(p[0], p[1], p[2], p[3], p[4]), // E1 x T2[1, 2]

	//	explicit.New(p[0], p[1], p[2]),       // E1 x T3[0]; E1 x T3[1]
	//	explicit.New(p[0], p[1], p[2], p[5]), // E1 x T3[2]

	//	explicit.New(p[2], p[3], p[0]), // T2[0, 1] x T3[0]
	//	explicit.New(p[2], p[3]),       // T2[0, 1] x T3[1]
	//	explicit.New(p[2], p[3], p[5]), // T2[0, 1] x T3[2]

	//	explicit.New(p[2], p[4], p[0]), // T2[0, 2] x T3[0]
	//	explicit.New(p[2], p[4]),       // T2[0, 2] x T3[1]
	//	explicit.New(p[2], p[4], p[5]), // T2[0, 2] x T3[2]

	//	explicit.New(p[3], p[4], p[0]), // T2[1, 2] x T3[0]
	//	explicit.New(p[3], p[4], p[2]), // T2[1, 2] x T3[1]
	//	explicit.New(p[3], p[4], p[5]), // T2[1, 2] x T3[2]
	//)

	nested := checkedNew(t,
		2,
		nestedA,
		nestedB,
	)
	expected := explicit.NewSet(
		// (E1 x T2[0, 1]) x (E11 x E12)
		// (E1 x T2[0, 2]) x (E11 x E12)
		// (E1 x T2[1, 2]) x (E11 x E12)
		// (E1 x T3[0]); (E1 x T3[1]) x (E11 x E12)
		// (T2[0, 1] x T3[0]) x (E11 x E12)
		// (T2[0, 1] x T3[1]) x (E11 x E12)
		// (T2[0, 2] x T3[0]) x (E11 x E12)
		// (T2[0, 2] x T3[1]) x (E11 x E12)
		// (T2[1, 2] x T3[0]) x (E11 x E12)
		// (T2[1, 2] x T3[1]) x (E11 x E12)
		explicit.New(p[0], p[1], p[2], p[3], p[4]),
		// (E1 x T2[0, 1]) x (E11 x E13)
		// (E1 x T2[0, 1]) x (E12 x E13)
		// (E1 x T2[0, 2]) x (E12 x E13)
		// (E1 x T2[1, 2]) x (E11 x E13)
		// (E1 x T2[1, 2]) x (E12 x E12)
		// (E1 x T3[0]); (E1 x T3[1]) x (E12 x E13)
		// (E1 x T3[2]) x (E12 x E13)
		// (T2[0, 1] x T3[2]) x (E11 x E12)
		// (T2[0, 2] x T3[2]) x (E11 x E12)
		// (T2[1, 2] x T3[0]) x (E11 x E13)
		// (T2[1, 2] x T3[1]) x (E11 x E13)
		// (T2[1, 2] x T3[2]) x (E11 x E12)
		// (T2[1, 2] x T3[2]) x (E11 x E13)
		explicit.New(p[0], p[1], p[2], p[3], p[4], p[5]),

		// (E1 x T2[0, 2]) x (E11 x E12)
		// => dedup
		// (E1 x T2[0, 2]) x (E11 x E13)
		// (T2[0, 2] x T3[0]) x (E11 x E13)
		// (T2[0, 2] x T3[1]) x (E11 x E13)
		// (T2[0, 2] x T3[2]) x (E11 x E13)
		explicit.New(p[0], p[1], p[2], p[4], p[5]),
		// (E1 x T2[0, 2]) x (E12 x E13)
		// => dedup

		// (E1 x T2[1, 2]) x (E11 x E12)
		// => dedup
		// (E1 x T2[1, 2]) x (E11 x E13)
		// => dedup
		// (E1 x T2[1, 2]) x (E12 x E12)
		// => dedup

		// (E1 x T3[0]); (E1 x T3[1]) x (E11 x E12)
		// => dedup
		// (E1 x T3[0]); (E1 x T3[1]) x (E11 x E13)
		// (E1 x T3[2]) x ()
		explicit.New(p[0], p[1], p[2], p[5]),
		// (E1 x T3[0]); (E1 x T3[1]) x (E12 x E13)
		// => dedup

		// (E1 x T3[2]) x (E11 x E12)
		// (T2[0, 1] x T3[0]) x (E11 x E13)
		// (T2[0, 1] x T3[1]) x (E11 x E13)
		// (T2[0, 1] x T3[2]) x (E11 x E13)
		explicit.New(p[0], p[1], p[2], p[3], p[5]),
		// (E1 x T3[2]) x (E11 x E13)
		// => dedup
		// (E1 x T3[2]) x (E12 x E13)
		// => dedup

		// (T2[0, 1] x T3[0]) x (E11 x E12)
		// => dedup
		// (T2[0, 1] x T3[0]) x (E11 x E13)
		// => dedup
		// (T2[0, 1] x T3[0]) x (E12 x E13)
		// (T2[0, 1] x T3[1]) x (E12 x E13)
		// (T2[0, 1] x T3[2]) x (E12 x E13)
		// (T2[0, 2] x T3[0]) x (E12 x E13)
		// (T2[0, 2] x T3[1]) x (E12 x E13)
		// (T2[0, 2] x T3[2]) x (E12 x E13)
		// (T2[1, 2] x T3[0]) x (E12 x E13)
		// (T2[1, 2] x T3[1]) x (E12 x E13)
		// (T2[1, 2] x T3[2]) x (E12 x E13)
		explicit.New(p[0], p[2], p[3], p[4], p[5]),

		// (T2[0, 1] x T3[1]) x (E11 x E12)
		// => dedup
		// (T2[0, 1] x T3[1]) x (E11 x E13)
		// => dedup
		// (T2[0, 1] x T3[1]) x (E12 x E13)
		// => dedup

		// (T2[0, 1] x T3[2]) x (E11 x E12)
		// => dedup
		// (T2[0, 1] x T3[2]) x (E11 x E13)
		// => dedup
		// (T2[0, 1] x T3[2]) x (E12 x E13)
		// => dedup

		// (T2[0, 2] x T3[0]) x (E11 x E12)
		// => dedup
		// (T2[0, 2] x T3[0]) x (E11 x E13)
		// => dedup
		// (T2[0, 2] x T3[0]) x (E12 x E13)
		// => dedup

		// (T2[0, 2] x T3[1]) x (E11 x E12)
		// => dedup
		// (T2[0, 2] x T3[1]) x (E11 x E13)
		// => dedup
		// (T2[0, 2] x T3[1]) x (E12 x E13)
		// => dedup

		// (T2[0, 2] x T3[2]) x (E11 x E12)
		// => dedup
		// (T2[0, 2] x T3[2]) x (E11 x E13)
		// => dedup
		// (T2[0, 2] x T3[2]) x (E12 x E13)
		// => dedup

		// (T2[1, 2] x T3[0]) x (E11 x E12)
		// => dedup
		// (T2[1, 2] x T3[0]) x (E11 x E13)
		// => dedup
		// (T2[1, 2] x T3[0]) x (E12 x E13)
		// => dedup

		// (T2[1, 2] x T3[1]) x (E11 x E12)
		// => dedup
		// (T2[1, 2] x T3[1]) x (E11 x E13)
		// => dedup
		// (T2[1, 2] x T3[1]) x (E12 x E13)
		// => dedup

		// (T2[1, 2] x T3[2]) x (E11 x E12)
		// => dedup
		// (T2[1, 2] x T3[2]) x (E11 x E13)
		// => dedup
		// (T2[1, 2] x T3[2]) x (E12 x E13)
		// => dedup
	)
	flat := nested.Expand()
	if assert.Equal(t, 6, flat.Size()) {
		assert.True(t, expected.IsEqual(flat), "Expected %s == %s", expected.String(), flat.String())
	}
}

func TestString(t *testing.T) {
	p := processes()

	nested := checkedNew(t,
		2,
		explicit.New(p[0], p[1], p[2]), // E1
		explicit.New(p[2], p[3], p[4]), // E2
		explicit.New(p[0], p[2], p[5]), // E3
	)
	assert.Regexp(t, "^Nested\\[2\\]\\{.*\\}$", nested.String())

}

func TestEqual(t *testing.T) {
	p := processes()
	nested1 := checkedNew(t,
		2,
		explicit.New(p[0], p[1], p[2]), // E1
		explicit.New(p[2], p[3], p[4]), // E2
		explicit.New(p[0], p[2], p[5]), // E3
	)

	// Equal
	{
		nested2 := checkedNew(t,
			2,
			explicit.New(p[0], p[1], p[2]), // E1
			explicit.New(p[2], p[3], p[4]), // E2
			explicit.New(p[0], p[2], p[5]), // E3
		)

		assert.True(t, nested1.Equal(nested2), "Expected %s to be equal to %s", nested1, nested2)
		assert.True(t, nested2.Equal(nested1), "Expected %s to be equal to %s", nested2, nested1)
	}

	// Different anyOf
	{
		nested2 := checkedNew(t,
			1,
			explicit.New(p[0], p[1], p[2]), // E1
			explicit.New(p[2], p[3], p[4]), // E2
			explicit.New(p[0], p[2], p[5]), // E3
		)

		assert.False(t, nested1.Equal(nested2), "Expected %s to not be equal to %s", nested1, nested2)
		assert.False(t, nested2.Equal(nested1), "Expected %s to not be equal to %s", nested2, nested1)
	}

	// Different inner sets
	{
		nested2 := checkedNew(t,
			2,
			explicit.New(p[0], p[1], p[2]), // E1
			explicit.New(p[2], p[3], p[4]), // E2
			explicit.New(p[0], p[1], p[5]), // E3
		)

		assert.False(t, nested1.Equal(nested2), "Expected %s to not be equal to %s", nested1, nested2)
		assert.False(t, nested2.Equal(nested1), "Expected %s to not be equal to %s", nested2, nested1)
	}

}

func BenchmarkHasher(b *testing.B) {
	p := processes()
	nested, err := New(2,
		explicit.New(p[0], p[1], p[2]), // E1
		explicit.New(p[2], p[3], p[4]), // E2
		explicit.New(p[0], p[2], p[5]), // E3
	)
	if err != nil {
		b.Fatal(err)
	}
	b.ResetTimer()

	for i := 0; i < b.N; i++ {
		Hasher(*nested, fnv.New64())
	}
}

func processes() []*process.TestProcess {
	out := make([]*process.TestProcess, 20)

	for i := 0; i < len(out); i++ {
		out[i] = &process.TestProcess{ManualID: process.ID(i)}
	}

	return out
}
