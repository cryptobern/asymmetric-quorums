package system

import "gitlab.inf.unibe.ch/crypto/2023.asymmetric.consensus/asymmetric-quorums/pkg/process"

// Asymmetric is an asymmetric failprone system, i.e. the collection
// of all processes' failprone systems. It consists solely of explicit
// symmetric systems.
type Asymmetric map[process.ID]Symmetric
