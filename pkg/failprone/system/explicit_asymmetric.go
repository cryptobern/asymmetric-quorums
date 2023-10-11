package system

import "gitlab.inf.unibe.ch/crypto/2023.asymmetric.consensus/asymmetric-quorums/pkg/process"

// ExplicitAsymmetric is an asymmetric failprone system, i.e. the collection
// of all processes' failprone systems. It consists solely of explicit
// symmetric systems.
type ExplicitAsymmetric map[process.ID]ExplicitSymmetric
