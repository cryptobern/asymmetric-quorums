// Package resolver allows resolving a nested threshold failprone system into a flat explicit one.
package resolver

import (
	"gitlab.inf.unibe.ch/crypto/2023.asymmetric.consensus/asymmetric-quorums/pkg/failprone/explicit"
	"gitlab.inf.unibe.ch/crypto/2023.asymmetric.consensus/asymmetric-quorums/pkg/failprone/threshold"
	"gitlab.inf.unibe.ch/crypto/2023.asymmetric.consensus/asymmetric-quorums/pkg/process"
	"gitlab.inf.unibe.ch/crypto/2023.asymmetric.consensus/asymmetric-quorums/pkg/set"
)

// Expandable is an interface for things which can be expanded into
// a set of explicit failprone sets.
type Expandable interface {
	Expand() *set.Set[explicit.Explicit]
}

// Nested allows representing arbitrarily nested failprone systems.
//
// The outmost layer is a k-out-of-n threshold selector. For its inner
// components it supports all of:
// - Explicit failprone sets (i.e. a set of processes)
// - Threshold failprone sets (i.e. a k-out-of-n threshold selector over a set of processes)
// - Other instances of `Nested`
type Nested struct {
	inner *set.Set[Expandable]
	anyOf int
}

// New creates a new nested failprone system
func New(anyOf int, inner ...Expandable) *Nested {
	return &Nested{set.New(inner...), anyOf}
}

// Expand recursively expands the nested system into a flat set of explicit sets.
func (nested *Nested) Expand() *set.Set[explicit.Explicit] {
	out := set.New[*process.Set]()

	// First expand all our inner (potentially nested) sets, producing one flat
	// Set[Set[Explicit]].
	// As we require a Set[Set[Set[Process]]] for the cartesian union below, we
	// extract the `.processes` from each explicit set.
	flattendedInner := set.New[*set.Set[*process.Set]]()
	for _, inner := range nested.inner.Items() {
		explicits := inner.Expand()

		explicitsProcesses := set.New[*process.Set]()
		for _, explicit := range explicits.Items() {
			tmp := explicit.ProcessSet()
			explicitsProcesses.Add(&tmp)
		}

		flattendedInner.Add(explicitsProcesses)
	}

	// Now iterate over all subsets of cardinality `nested.anyOf` of `flattendedInner`:
	flattendedInner.PowersetSubsetOfSizeIterator(
		func(subset *set.Set[*set.Set[*process.Set]]) bool {
			// Calculate the cartesian union over the subset of cardinalitly `nested.anyOf`
			union := set.CartesianUnion(subset.Items()...)

			// And add it to the output
			out = out.Union(union)

			// Consume all elements
			return true
		},
		&nested.anyOf)

	outExplicit := set.New[explicit.Explicit]()
	for _, processes := range out.Items() {
		outExplicit.Add(explicit.New(processes.Items()...))
	}

	return outExplicit
}

func foo() {
	nested := Nested{
		inner: set.New[Expandable](
			threshold.New(3,
				&process.TestProcess{ManualID: 0},
				&process.TestProcess{ManualID: 1},
				&process.TestProcess{ManualID: 2},
			),
		),
	}

	_ = nested

}
