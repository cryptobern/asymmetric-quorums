package selector

import "gitlab.inf.unibe.ch/crypto/2023.asymmetric.consensus/asymmetric-quorums/pkg/set"

// Expandable is an interface for selectors which can be expanded into a set of
// explicit selectors.
type Expandable interface {
	Expand() set.Generic[Explicit]
}
