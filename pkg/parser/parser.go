// Package parser allows parsing JSON-based failprone system specification as used by e.g Stellar.
package parser

import (
	"bytes"
	"encoding/json"
	"fmt"
	"strconv"
)

// SystemConfiguration is a collection of different asymmetric failprone systems.
type SystemConfiguration struct {
	Systems map[string]AsymmetricFailproneSystem
}

// UnmarshalJSON deserializes a JSON string into an instance of SystemConfiguration.
func (config *SystemConfiguration) UnmarshalJSON(b []byte) error {
	var systems map[string]AsymmetricFailproneSystem

	err := json.Unmarshal(b, &systems)
	if err != nil {
		return err
	}

	config.Systems = systems

	return nil
}

// AsymmetricFailproneSystem is the specification of the global
// asymmetric failprone system.
type AsymmetricFailproneSystem struct {
	Processes []Process
}

// UnmarshalJSON deserializes a JSON string into an instance of AsymmetricFailproneSystem.
func (system *AsymmetricFailproneSystem) UnmarshalJSON(b []byte) error {
	// Inbound JSON documents have the form:
	// [
	//   { "select": 1, "out-of": [...] },
	//   { "select": 2, "out-of": [...] },
	// ]
	// Where the JSON array contains one entry per process, which can be
	// unmarshaled into the `Process` type.
	//
	var processes []Process
	err := json.Unmarshal(b, &processes)
	if err != nil {
		return err
	}

	system.Processes = processes

	return nil
}

// Identity is the unique identity of a process.
type Identity string

// UnmarshalJSON deserializes a JSON string into an instance of `Identity`.
func (id *Identity) UnmarshalJSON(b []byte) error {
	// Try parsing as a string first.
	var s string
	err := json.Unmarshal(b, &s)
	if err == nil {
		*id = Identity(s)
		return nil
	}

	// Otherwise as an integer
	var i int
	err = json.Unmarshal(b, &i)
	if err == nil {
		*id = Identity(strconv.FormatInt(int64(i), 10))
		return nil
	}

	return fmt.Errorf("Could not parse process identity as either a string or integer")
}

// Process is the specification of a single process in the system.
type Process struct {
	PubKey          Identity
	FailproneSystem FailproneSystem
}

// UnmarshalJSON deserializes a JSON string into an instance of Process.
func (process *Process) UnmarshalJSON(b []byte) error {
	// Copy of type so we can call the default unmarshal method without causing a loop.
	type ProcessCopy Process
	processCopy := ProcessCopy(*process)

	// We need to use an explicit decoder so we can tell it to bail out on
	// unknown fields in the JSON document.
	dec := json.NewDecoder(bytes.NewReader(b))
	dec.DisallowUnknownFields()

	err := dec.Decode(&processCopy)
	if err != nil {
		return err
	}
	*process = Process(processCopy)

	var nullFailproneSystem FailproneSystem
	if process.PubKey == "" || process.FailproneSystem == nullFailproneSystem {
		return fmt.Errorf("Incomplete process specification")
	}

	return nil
}

// FailproneSystem is a single process' failprone system specification.
//
// After deserialization, one of `threshold` and `explicit` will be nil,
// and the other one will contain the data.
// Poor man's enums.
type FailproneSystem struct {
	threshold *ThresholdSelector
	explicit  *ExplicitSelector
}

// UnmarshalJSON deserializes a JSON string into an instance of FailproneSystem.
func (system *FailproneSystem) UnmarshalJSON(b []byte) error {
	// Try parsing as a threshold selector
	var threshold ThresholdSelector
	err := json.Unmarshal(b, &threshold)
	if err == nil {
		system.threshold = &threshold
		system.explicit = nil
		return nil
	}

	// If it failed, retry as an explicit selector
	var explicit ExplicitSelector
	err = json.Unmarshal(b, &explicit)
	if err == nil {
		system.explicit = &explicit
		system.threshold = nil
		return nil
	}

	return err
}

// ThresholdSelector is a k-out-of-n threshold selector.
//
// The selector's "out-of" set is split into two fields. `OutOfProcesses` contains the explicit processes,
// `OutOfThresholdselector` the nested threshold selectors, over which this threshold selector operatoes.
type ThresholdSelector struct {
	Select int
	// Raw JSON value behind the `out-of` key to delay unmarshalling.
	//
	// Not useful for consumers, but has to be exported for unmarshalling to work.
	OutOf                   []json.RawMessage `json:"out-of"`
	OutOfProcesses          []Identity
	OutOfThresholdSelectors []ThresholdSelector
}

// UnmarshalJSON deserializes a JSON string into an instance of Thresholdselector.
//
// It can handle arbitrarily deeply nested threshold selectors, although it does so recursively
// so the cost is one stack level per nesting.
func (selector *ThresholdSelector) UnmarshalJSON(b []byte) error {
	// Copy of type so we can call the default unmarshal method without causing a loop.
	type ThresholdSelectorCopy ThresholdSelector
	selectorCopy := ThresholdSelectorCopy(*selector)

	// We need to use an explicit decoder so we can tell it to bail out on
	// unknown fields in the JSON document.
	dec := json.NewDecoder(bytes.NewReader(b))
	dec.DisallowUnknownFields()

	err := dec.Decode(&selectorCopy)
	if err != nil {
		return err
	}
	*selector = ThresholdSelector(selectorCopy)

	// Golang's encoding/json doesn't support specifying required fields when decoding into a struct.
	if selector.Select == 0 || len(selector.OutOf) == 0 {
		return fmt.Errorf("Incomplete threshold selector specification")
	}

	// Before returning we want to unset the OutOf field so we don't carry
	// that garbage with us forever.
	// And yes, the lambda is the best way I have found to do this.
	defer func() { selector.OutOf = nil }()

	// The out-of set can contain both threshold selectors as well as explicit
	// process identities, so we parse each one individually, rather than all at once
	// as a slice of one or the other.
	for _, r := range selector.OutOf {
		// First attempt parsing it as a process identity
		var id Identity
		err = json.Unmarshal(r, &id)
		if err == nil {
			selector.OutOfProcesses = append(selector.OutOfProcesses, id)
			continue
		}

		// Then as a nested threshold specifier
		var nested ThresholdSelector
		err = json.Unmarshal(r, &nested)
		if err == nil {
			selector.OutOfThresholdSelectors = append(selector.OutOfThresholdSelectors, nested)
			continue
		}

		if err != nil {
			// Unable to parse this one element
			return fmt.Errorf("Out-of element could be parsed as neither `Identity` nor `ThresholdSelector`: %v", r)
		}

	}

	return nil
}

// ExplicitSelector is a failprone system defined as an explicit set of process sets.
type ExplicitSelector struct {
	ProcessSets [][]Identity
}

// UnmarshalJSON deserializes a JSON string into an instance of ExplicitSelector.
func (selector *ExplicitSelector) UnmarshalJSON(b []byte) error {
	var processSets [][]Identity

	err := json.Unmarshal(b, &processSets)
	if err != nil {
		return err
	}

	selector.ProcessSets = processSets
	return nil
}
