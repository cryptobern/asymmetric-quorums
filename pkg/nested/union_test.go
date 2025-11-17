package nested

// import (
// 	"testing"
//
// 	"github.com/stretchr/testify/assert"
// 	"gitlab.inf.unibe.ch/crypto/2023.asymmetric.consensus/asymmetric-quorums/pkg/failprone/explicit"
// )
//
// func TestNewUnion(t *testing.T) {
// 	p := processes()
//
// 	union := NewUnion(
// 		explicit.New(p[0], p[1]),
// 		explicit.New(p[4], p[5], p[6]),
// 		explicit.New(p[10]),
// 	)
// 	assert.Equal(t, 3, union.inner.Size())
// }
//
// func TestExpandUnionOfExplicitSets(t *testing.T) {
// 	p := processes()
//
// 	union := NewUnion(
// 		explicit.New(p[0], p[1]),
// 		explicit.New(p[4], p[5], p[6]),
// 		explicit.New(p[10]),
// 	)
//
// 	flat := union.Expand()
// 	expected := explicit.NewSet(
// 		explicit.New(p[0], p[1], p[4], p[5], p[6], p[10]),
// 	)
// 	if assert.Equal(t, 1, flat.Size()) {
// 		assert.True(t, expected.IsEqual(flat), "Expected %s == %s", expected.String(), flat.String())
// 	}
// }
//
// func TestExpandUnionOfThresholdSets(t *testing.T) {
// 	p := processes()
//
// 	union := NewUnion(
// 		checkedThreshold(t, 1, p[0], p[1]),
// 		checkedThreshold(t, 2, p[4], p[5], p[6]),
// 		explicit.New(p[10]),
// 	)
//
// 	flat := union.Expand()
// 	expected := explicit.NewSet(
// 		explicit.New(p[0], p[4], p[5], p[10]),
// 		explicit.New(p[0], p[4], p[6], p[10]),
// 		explicit.New(p[0], p[5], p[6], p[10]),
// 		explicit.New(p[1], p[4], p[5], p[10]),
// 		explicit.New(p[1], p[4], p[6], p[10]),
// 		explicit.New(p[1], p[5], p[6], p[10]),
// 	)
// 	if assert.Equal(t, 6, flat.Size()) {
// 		assert.True(t, expected.IsEqual(flat), "Expected %s == %s", expected.String(), flat.String())
// 	}
// }
