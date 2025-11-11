package quorum

import "gitlab.inf.unibe.ch/crypto/2023.asymmetric.consensus/asymmetric-quorums/pkg/process"

// AsymmetricSystem is an asymmetric quorum system, i.e. the collection of
// every process' quorum system.
type AsymmetricSystem map[process.ID]System
