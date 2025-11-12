package parser

import (
	"encoding/binary"
	"encoding/json"
	"fmt"
	"hash"
	"strconv"

	"gitlab.inf.unibe.ch/crypto/2023.asymmetric.consensus/asymmetric-quorums/pkg/failprone"
	"gitlab.inf.unibe.ch/crypto/2023.asymmetric.consensus/asymmetric-quorums/pkg/failprone/explicit"
	"gitlab.inf.unibe.ch/crypto/2023.asymmetric.consensus/asymmetric-quorums/pkg/failprone/system"
	"gitlab.inf.unibe.ch/crypto/2023.asymmetric.consensus/asymmetric-quorums/pkg/failprone/threshold"
	"gitlab.inf.unibe.ch/crypto/2023.asymmetric.consensus/asymmetric-quorums/pkg/nested"
	"gitlab.inf.unibe.ch/crypto/2023.asymmetric.consensus/asymmetric-quorums/pkg/process"
	"gitlab.inf.unibe.ch/crypto/2023.asymmetric.consensus/asymmetric-quorums/pkg/quorum"
	nativeSelector "gitlab.inf.unibe.ch/crypto/2023.asymmetric.consensus/asymmetric-quorums/pkg/selector"
	"gitlab.inf.unibe.ch/crypto/2023.asymmetric.consensus/asymmetric-quorums/pkg/set"
)

// AsymmetricFailproneSystemDictionary is a collection of different asymmetric failprone systems.
type AsymmetricFailproneSystemDictionary struct {
	Systems map[string]AsymmetricSystem
}

// UnmarshalJSON deserializes a JSON string into an instance of SystemConfiguration.
func (config *AsymmetricFailproneSystemDictionary) UnmarshalJSON(b []byte) error {
	var systems map[string]AsymmetricSystem

	err := json.Unmarshal(b, &systems)
	if err != nil {
		return err
	}

	config.Systems = systems

	return nil
}

// GenerateProcessIdentityMap generates a unique mapping between the string
// identities of processes and the numerical IDs required by internal data types.
func GenerateProcessIdentityMap(asymmetricSystem *AsymmetricSystem) ProcessIdentityMap {
	lookup := NewProcessIdentityMap()
	unusedID := 1
	for _, proc := range asymmetricSystem.Processes {
		if _, ok := lookup.FromString(proc.PubKey.Identity); !ok {
			identity := Identity{id: process.ID(unusedID), Identity: proc.PubKey.Identity}
			lookup.Establish(identity)
			unusedID++
		}
	}

	return lookup
}

// AsymmetricSystem is the specification of the global asymmetric failprone
// system.
type AsymmetricSystem struct {
	Processes []Process
}

// UnmarshalJSON deserializes a JSON string into an instance of AsymmetricFailproneSystem.
func (asymmetricSystem *AsymmetricSystem) UnmarshalJSON(b []byte) error {
	// Inbound JSON documents have the form:
	// [
	//   { "select": 1, "out-of": [...] },
	//   { "select": 2, "out-of": [...] },
	// ]
	// Where the JSON array contains entries of either type `Process` or
	// `Meta`, so we have to be able to handle either.
	//
	// To do this, the only way I have found is to first deserialize into []interface{},
	// serialize each entry back into []byte, then try whether it can be
	// deserialized into either Meta or Process.
	// Ugly, I know.
	processes := make([]Process, 0)

	var entries []interface{}
	err := json.Unmarshal(b, &entries)
	if err != nil {
		return err
	}

	for _, entry := range entries {
		// Try to parse as Meta entry first
		entryBytes, err := json.Marshal(entry)
		if err != nil {
			return err
		}

		var m Meta
		err = json.Unmarshal(entryBytes, &m)
		if err != nil {
			return err
		}

		if m.Meta != nil {
			continue
		}

		// If it was not a Meta entry, it's gotta be a Process one.
		var p Process
		err = json.Unmarshal(entryBytes, &p)
		if err != nil {
			return err
		}

		if err == nil {
			processes = append(processes, p)
		}
	}

	asymmetricSystem.Processes = processes

	return nil
}

// ToNativeQuorum turns the parsed structure into a native asymmetric quorum system.
//
// In addition to the resulting asymmetric quorum system this will also return
// the map used to map the potentially arbitrary unique process IDs to
// numerical ones.
//
// If no process identity map is supplied (i.e. `lookup` is left as `nil`), one is generated
// by [GenerateProcessIdentityMap].
func (asymmetricSystem *AsymmetricSystem) ToNativeQuorum(lookup *ProcessIdentityMap) (quorum.AsymmetricSystem, ProcessIdentityMap) {
	out := make(quorum.AsymmetricSystem)

	if lookup == nil {
		tmp := GenerateProcessIdentityMap(asymmetricSystem)
		lookup = &tmp
	}
	asymmetricSystem.AssignNumericalIDsToProcesses(*lookup)

	for _, process := range asymmetricSystem.Processes {
		if process.QuorumSystem.isEmpty {
			panic(fmt.Sprintf("AsymmetricSystem.ToNativeQuorum: Encountered empty quorum system for process %s. Conversion from failprone system not yet implemented.", process.PubKey.String()))
		}

		native := process.QuorumSystem.ToNative()
		_ = native
		symmetricSystem := quorum.NewSystem(native)
		out[process.PubKey.ID()] = symmetricSystem
	}

	return out, *lookup
}

// ToNativeFailprone turns the parsed structure into a native asymmetric failprone system.
//
// In addition to the native asymmetric system this will also retun the map used to map the
// potentially arbitrary unique process IDs to numerical ones.
//
// If no process identity map is supplied (i.e. `lookup` is left as `nil`), one is generated
// by [GenerateProcessIdentityMap].
func (asymmetricSystem *AsymmetricSystem) ToNativeFailprone(lookup *ProcessIdentityMap) (system.Asymmetric, ProcessIdentityMap) {
	out := make(system.Asymmetric)

	if lookup == nil {
		tmp := GenerateProcessIdentityMap(asymmetricSystem)
		lookup = &tmp
	}
	asymmetricSystem.AssignNumericalIDsToProcesses(*lookup)

	// We construct the universe as an explicit set, using the mapped process identities.
	// This will work as, when manipulating quorum sets down below, the process identities
	// contained within the quorum's explicit sets will also have been mapped due to the call
	// to AssignNumericalIDsToProcesses above.
	identities := lookup.Identities()
	processes := make([]process.Process, 0, len(identities))
	for i := range len(identities) {
		processes = append(processes, &identities[i])
	}
	universe := process.NewSet(processes...)

	for _, process := range asymmetricSystem.Processes {
		if process.FailproneSystem.isEmpty {
			// Process specifies a quorum system instead of a failprone system,
			// so we'll construct the canonical failprone system.
			expandedQuorum := process.QuorumSystem.ToNativeFailprone().Expand()

			failproneSets := make([]nested.Expandable, 0, expandedQuorum.Size())
			for _, quorumSet := range expandedQuorum.Items() {
				quorumProcesses := quorumSet.ProcessSet()

				failproneProcesses := universe.Difference(quorumProcesses)
				explicit := explicit.NewFromProcessSet(*failproneProcesses)
				failproneSets = append(failproneSets, explicit)
			}

			nested, err := nested.New(1, failproneSets...)
			if err != nil {
				// Will only happen if anyOf > len(failproneSets) which must not be the case
				panic(fmt.Sprintf("AsymmetricFailproneSystem.ToNative(): Error initializing nested selector: %v", err))
			}
			symmetricFailproneSystem := system.NewSymmetric(nested)
			out[process.PubKey.ID()] = symmetricFailproneSystem
		} else {
			native := process.FailproneSystem.ToNativeFailprone()
			symmetricSystem := system.NewSymmetric(native)
			out[process.PubKey.ID()] = symmetricSystem
		}
	}

	return out, *lookup
}

// AssignNumericalIDsToProcesses assigns a unique numerical ID to each process
// based on its unique string ID.
//
// This modifies `AsymmetricFailproneSystem.Processes` in-place.
func (asymmetricSystem *AsymmetricSystem) AssignNumericalIDsToProcesses(lookup ProcessIdentityMap) {
	// Propagate changed process IDs downwards
	for idx := 0; idx < len(asymmetricSystem.Processes); idx++ {
		asymmetricSystem.Processes[idx].AssignProcessIDs(lookup)
	}
}

// Meta is non-required meta information about a system
type Meta struct {
	// We use a pointer so we can check whether it was present during
	// deserialization.
	Meta    *bool `json:"_meta"`
	Comment string
}

// Process is the specification of a single process in the system.
type Process struct {
	PubKey          Identity
	QuorumSystem    Selector
	FailproneSystem Selector
}

// UnmarshalJSON deserializes a JSON string into an instance of Process.
func (process *Process) UnmarshalJSON(b []byte) error {
	// Copy of type so we can call the default unmarshal method without causing a loop.
	type ProcessCopy Process
	processCopy := ProcessCopy(*process)

	err := json.Unmarshal(b, &processCopy)
	if err != nil {
		return err
	}

	// If the failprone system is empty, the quorum system must not be.
	// In this case Selector.UnmarshalJSON will have unmarshaled the FailproneSystem
	// but set its isEmpty flag, while QuorumSystem will not have been unmarshaled and
	// thus be left as its null object.
	// The case processCopy.QuorumSystem.isEmpty is not possible due to the JSON specification
	// but left in for robustness too.
	var nullSelector Selector
	if processCopy.FailproneSystem.isEmpty &&
		(processCopy.QuorumSystem == nullSelector || processCopy.QuorumSystem.isEmpty) {
		return fmt.Errorf("If failprone system is empty, quorum system must be present")
	}

	*process = Process(processCopy)

	return nil
}

// AssignProcessIDs assigns numerical IDs to processes based on the supplied lookup table.
func (process *Process) AssignProcessIDs(lookup ProcessIdentityMap) {
	process.PubKey.id = lookup.FromStringOrPanic(process.PubKey.Identity).id

	process.FailproneSystem.AssignProcessIDs(lookup)
	process.QuorumSystem.AssignProcessIDs(lookup)
}

// Selector is a selection of processes in the universe.
//
// After deserialization, one of `threshold` and `explicit` will be nil,
// and the other one will contain the data.
// Poor man's enums.
type Selector struct {
	threshold *ThresholdSelector
	explicit  *ExplicitSelector
	isEmpty   bool
}

// ToNative turns the parsed structure into a native selector.
func (selector *Selector) ToNative() nativeSelector.Selector {
	if selector.explicit != nil {
		return selector.explicit.ToNative()
	} else if selector.threshold != nil {
		return selector.threshold.ToNative()
	}

	panic(fmt.Sprintf(
		"Selector.ToNative(): In invalid state %+v, is neither explicit nor threshold system.",
		selector,
	))
}

// ToNativeFailprone turns the parsed structure into a native failprone selector.
func (selector *Selector) ToNativeFailprone() failprone.Failprone {
	if selector.explicit != nil {
		return selector.explicit.ToNativeFailprone()
	} else if selector.threshold != nil {
		return selector.threshold.ToNativeFailprone()
	}

	panic(fmt.Sprintf(
		"Selector.ToNativeFailprone(): In invalid state %+v, is neither explicit nor threshold system.",
		selector,
	))
}

// UnmarshalJSON deserializes a JSON string into an instance of FailproneSystem.
func (selector *Selector) UnmarshalJSON(b []byte) error {
	// Try parsing as an empty selector. If we don't do this then
	// the first of the two cases below will happily Unmarshal the
	// data into a null object of the respective type, which is less
	// convenient to handle than if we can explicitly note down that this happened.
	//
	// The actual key and value types of the map don't matter, except
	// they should not cover any of the other valid options. So e.g. a
	// map[string][]int would be a bad idea as it'd cover ExplicitSelector.
	// TODO I don't actually understand the need for this anymore.
	var empty map[string]string
	err := json.Unmarshal(b, &empty)
	if err == nil {
		// For sanity purposes we still ensure it's empty though
		if len(empty) != 0 {
			panic("Not-empty selector matched empty selector")
		}

		selector.isEmpty = true
		selector.explicit = nil
		selector.threshold = nil
		return nil
	}

	// At this point it could be either a threshold selector, or an explicit
	// selector. We can guess which one it's supposed to be by checking whether
	// it's a JSON hashmap (= threshold selector) or a JSON array (= explicit
	// selector).

	var detector any
	err = json.Unmarshal(b, &detector)
	if err != nil {
		// Might not be valid JSON at all? Although that should have been caught
		// much earlier by e.g. the JSON spec.
		return fmt.Errorf("Failed to deserialize selector: %v", err)
	}

	switch detector.(type) {
	case []any:
		var explicit ExplicitSelector
		err := json.Unmarshal(b, &explicit)
		if err != nil {
			return fmt.Errorf("Failed to deserialize `%s` to explicit selector: %v", b, err)
		}
		selector.isEmpty = false
		selector.explicit = &explicit
		selector.threshold = nil
		return nil
	case map[string]any:
		var threshold ThresholdSelector
		err := json.Unmarshal(b, &threshold)
		if err != nil {
			return fmt.Errorf("Failed to deserialize `%s` to threshold selector: %v", b, err)
		}
		selector.isEmpty = false
		selector.threshold = &threshold
		selector.explicit = nil
		return nil
	default:
		return fmt.Errorf("Failed to deserialize `%s` to selector: Looks like neither threshold nor explicit", b)
	}
}

// AssignProcessIDs assigns numerical IDs to processes based on the supplied lookup table.
func (selector *Selector) AssignProcessIDs(lookup ProcessIdentityMap) {
	if selector.explicit != nil {
		selector.explicit.AssignProcessIDs(lookup)
	}
	if selector.threshold != nil {
		selector.threshold.AssignProcessIDs(lookup)
	}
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

	err := json.Unmarshal(b, &selectorCopy)
	if err != nil {
		return err
	}
	*selector = ThresholdSelector(selectorCopy)

	if selector.Select < 0 {
		return fmt.Errorf("Cannot select negative number of elements")
	}

	if selector.Select > len(selector.OutOf) {
		err := fmt.Errorf(
			"Cannot select %d elements out of array of %d elements",
			selector.Select,
			len(selector.OutOf),
		)
		return err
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

// ToNative turns the parsed structure into a native threshold selector type.
func (selector *ThresholdSelector) ToNative() nativeSelector.Selector {
	if len(selector.OutOfThresholdSelectors) == 0 {
		// This is a selector purely over processes, so we can return a single
		// threshold selector over those.

		processes := identitiesToProcesses(selector.OutOfProcesses)
		sel, err := nativeSelector.NewThreshold(selector.Select, processes...)
		if err != nil {
			// An error is returned if anyOf > the number of inner items, which
			// should be impossible due to the JSON spec. Something went wrong.
			panic(fmt.Sprintf(
				"ThresholdSelector.ToNative(): native.NewThreshold() returned error %v. No inner items?\n\tInner state: %+v",
				err, selector,
			))
		}

		return &sel
	}

	// Otherwise, we'll return a nested threshold selector over all processes and
	// nested selectors it contains.
	innerCount := len(selector.OutOfThresholdSelectors) + len(selector.OutOfProcesses)
	inner := make([]nativeSelector.Selector, 0, innerCount)

	// Add all nested threshold selectors
	for _, threshSel := range selector.OutOfThresholdSelectors {
		inner = append(inner, threshSel.ToNative())
	}

	// Then, all the direct processes as a single explicit selector each
	for _, proc := range selector.OutOfProcesses {
		// Mind loop variable scope as we use add a pointer to the slice.
		procCopy := proc
		tmp := nativeSelector.NewExplicit(&procCopy)
		inner = append(inner, &tmp)
	}

	sel, err := nativeSelector.NewNested(selector.Select, inner...)

	if err != nil {
		// nested.New() returns an error only if anyOf exceeds the number of inner items.
		// Due to the JSON schema we have at least one item, so this cannot happen.
		panic(fmt.Sprintf(
			"ThresholdSelector.ToNative(): native.NewNested() returned error %v. No inner items?\n\tInner state: %+v",
			err, selector,
		))
	}

	return &sel
}

// ToNativeFailprone turns the parsed structure into a native threshold selector type.
func (selector *ThresholdSelector) ToNativeFailprone() failprone.Failprone {
	if len(selector.OutOfThresholdSelectors) == 0 {
		// If it's a threshold selector purely over processes, we'll return a single
		// threshold selector, 'inlining' all the 1-out-of-1 explicit selectors.
		processes := identitiesToProcesses(selector.OutOfProcesses)
		sel, err := threshold.New(selector.Select, processes...)
		if err != nil {
			// threshold.New() returns an error only if anyOf exceeds the number of inner items.
			// Due to the JSON schema we have at least one item, so this cannot happen.
			panic(fmt.Sprintf(
				"ThresholdSelector.ToNativeFailprone(): threshold.New() returned error %v. No inner items?\n\tInner state: %+v",
				err, selector,
			))
		}

		return sel
	}

	// Otherwise we return a nested threshold selector.
	innerCount := len(selector.OutOfThresholdSelectors) + len(selector.OutOfProcesses)
	inner := make([]nested.Expandable, 0, innerCount)

	// First add all threshold selectors
	for _, thresholdSelector := range selector.OutOfThresholdSelectors {
		nativeThresholdSelector := thresholdSelector.ToNativeFailprone()
		inner = append(inner, nativeThresholdSelector)
	}

	// And now all direct processes as single explicit selectors
	for _, proc := range selector.OutOfProcesses {
		// Mind loop variable scope as we use add a pointer to the slice.
		procCopy := proc
		inner = append(inner, explicit.New(&procCopy))
	}

	sel, err := nested.New(selector.Select, inner...)

	if err != nil {
		// nested.New() returns an error only if anyOf exceeds the number of inner items.
		// Due to the JSON schema we have at least one item, so this cannot happen.
		panic(fmt.Sprintf(
			"ThresholdSelector.ToNativeFailprone(): nested.New() returned error %v. No inner items?\n\tInner state: %+v",
			err, selector,
		))
	}

	return sel
}

// AssignProcessIDs assigns numerical IDs to processes based on the supplied lookup table.
func (selector *ThresholdSelector) AssignProcessIDs(lookup ProcessIdentityMap) {
	// Assign process IDs of direct processes
	for i := 0; i < len(selector.OutOfProcesses); i++ {
		selector.OutOfProcesses[i].id = lookup.FromStringOrPanic(selector.OutOfProcesses[i].Identity).id
	}

	// And delegate to each nested threshold selector
	for i := 0; i < len(selector.OutOfThresholdSelectors); i++ {
		selector.OutOfThresholdSelectors[i].AssignProcessIDs(lookup)
	}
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

// ToNative turns the parsed structure into a native explicit selector type.
//
// May return either a single selector.Explicit, or a 1-out-of-n selector.Nested
// containing multiple selector.Explicit depending on the number of sets.
func (selector *ExplicitSelector) ToNative() nativeSelector.Selector {
	// If the selector contains a single process set only, we'll return an explicit selector.
	if len(selector.ProcessSets) == 1 {
		processes := identitiesToProcesses(selector.ProcessSets[0])
		tmp := nativeSelector.NewExplicit(processes...)
		return &tmp
	}

	// Otherwise a 1-out-of-n nested selector containing explicit selectors.
	explicits := make([]nativeSelector.Selector, len(selector.ProcessSets))

	for idx, identities := range selector.ProcessSets {
		processes := identitiesToProcesses(identities)
		tmp := nativeSelector.NewExplicit(processes...)
		explicits[idx] = &tmp
	}

	sel, err := nativeSelector.NewNested(1, explicits...)
	if err != nil {
		// nativeSelector.NewNested() returns an error only if anyOf exceeds the number of inner items.
		// Due to the JSON schema we have at least one item, so this cannot happen.
		panic(fmt.Sprintf(
			"ExplicitSelector.ToNative(): selector.NewNested() returned error %v. No inner items?\n\tInner state: %+v",
			err, selector,
		))

	}
	return &sel
}

// ToNativeFailprone turns the parsed structure into a native explicit selector type.
//
// May return either a single explicit.Explicit, or a 1-out-of-n nested.Nested
// containing multiple explicit.Explicit depending on the number of sets.
func (selector *ExplicitSelector) ToNativeFailprone() failprone.Failprone {
	// If the selector contains a single process set only, we'll return an explicit selector.
	if len(selector.ProcessSets) == 1 {
		processes := identitiesToProcesses(selector.ProcessSets[0])
		return explicit.New(processes...)
	}

	// Otherwise a 1-out-of-n nested selector containing explicit selectors.
	explicits := make([]nested.Expandable, len(selector.ProcessSets))

	for idx, identities := range selector.ProcessSets {
		processes := identitiesToProcesses(identities)
		explicits[idx] = explicit.New(processes...)
	}

	sel, err := nested.New(1, explicits...)
	if err != nil {
		// nested.New() returns an error only if anyOf exceeds the number of inner items.
		// Due to the JSON schema we have at least one item, so this cannot happen.
		panic(fmt.Sprintf(
			"ExplicitSelector.ToNative(): nested.New() returned error %v. No inner items?\n\tInner state: %+v",
			err, selector,
		))

	}
	return sel
}

// AssignProcessIDs assigns numerical IDs to processes based on the supplied lookup table.
func (selector *ExplicitSelector) AssignProcessIDs(lookup ProcessIdentityMap) {
	for _, processSet := range selector.ProcessSets {
		for i := range processSet {
			processSet[i].id = lookup.FromStringOrPanic(processSet[i].Identity).id
		}
	}
}

// ProcessIdentityMap is a map between the unique string identifiers
// supported by the JSON format and the numerical identifiers required
// by the native data types.
type ProcessIdentityMap struct {
	identityByString    map[string]Identity
	identityByNumerical map[process.ID]Identity
}

// NewProcessIdentityMap initializes a new instance of ProcessIdentityMap.
func NewProcessIdentityMap() ProcessIdentityMap {
	return ProcessIdentityMap{
		identityByString:    make(map[string]Identity),
		identityByNumerical: make(map[process.ID]Identity),
	}
}

// FromNumerical returns the string identity of a process given its integer ID.
func (pidMap *ProcessIdentityMap) FromNumerical(id process.ID) (Identity, bool) {
	out, ok := pidMap.identityByNumerical[id]
	return out, ok
}

// FromNumericalOrPanic returns the mapped ID given a [Identity].
//
// Will panic if the map has no entry for the entry.
func (pidMap *ProcessIdentityMap) FromNumericalOrPanic(id process.ID) Identity {
	identity, ok := pidMap.FromNumerical(id)

	if !ok {
		panic(fmt.Sprintf("Process identity map has no entry for identity \"%d\"", id))
	}

	return identity
}

// Establish records the mapping between the string-based and numerical identities.
func (pidMap *ProcessIdentityMap) Establish(identity Identity) {
	pidMap.identityByNumerical[identity.id] = identity
	pidMap.identityByString[identity.Identity] = identity
}

// Populate populates the process identity map from a supplied mapping of
// string IDs to numerical ones.
func (pidMap *ProcessIdentityMap) Populate(values map[string]process.ID) {
	for stringIdentity, numericalIdentity := range values {
		identity := Identity{id: numericalIdentity, Identity: stringIdentity}
		pidMap.Establish(identity)
	}
}

// FromString returns the integer ID of a process given its string identity.
func (pidMap *ProcessIdentityMap) FromString(id string) (Identity, bool) {
	out, ok := pidMap.identityByString[id]
	return out, ok
}

// FromStringOrPanic returns the mapped ID given a string-based identity.
//
// Will panic if the map has no entry for the entry.
func (pidMap *ProcessIdentityMap) FromStringOrPanic(id string) Identity {
	numericalID, ok := pidMap.FromString(id)

	if !ok {
		panic(fmt.Sprintf("Process identity map has no entry for identity \"%s\"", id))
	}

	return numericalID
}

// Identities returns the slices of identities.
func (pidMap *ProcessIdentityMap) Identities() []Identity {
	out := make([]Identity, 0, len(pidMap.identityByNumerical))

	for _, identity := range pidMap.identityByNumerical {
		out = append(out, identity)
	}

	return out
}

// IdentityHasher hashes items of type Identity.
func IdentityHasher(item Identity, hsh hash.Hash64) uint64 {
	buf := make([]byte, 1+len(item.Identity)+8)

	buf[0] = set.IdentityDomainSeparation
	copy(buf[1:1+len(item.Identity)], []byte(item.Identity))
	binary.LittleEndian.PutUint64(buf[1+len(item.Identity):], uint64(item.id))

	hsh.Write(buf)

	return hsh.Sum64()
}

// Identity is the unique identity of a process.
type Identity struct {
	Identity string
	id       process.ID
}

// UnmarshalJSON deserializes a JSON string into an instance of `Identity`.
func (id *Identity) UnmarshalJSON(b []byte) error {
	// Try parsing as a string first.
	var s string
	err := json.Unmarshal(b, &s)
	if err == nil {
		*id = Identity{Identity: s}
		return nil
	}

	// Otherwise as an integer
	var i int
	err = json.Unmarshal(b, &i)
	if err == nil {
		*id = Identity{Identity: strconv.FormatInt(int64(i), 10)}
		return nil
	}

	return fmt.Errorf("Could not parse process identity as either a string or integer")
}

// ID returns the identity's unique ID.
func (id *Identity) ID() process.ID {
	return id.id
}

func (id *Identity) String() string {
	return fmt.Sprintf("%s (%d)", id.Identity, id.id)
}

// identitiesToProcesses converts a slice of Identity to a slice of Process.
//
// Identity implements the Process interface, so this conversion is guaranteed to work.
// However as structs and the interfaces they implement have different memory layouts,
// this is an O(n) operation which copies elements.
func identitiesToProcesses(input []Identity) []process.Process {
	output := make([]process.Process, len(input))

	for i := range input {
		output[i] = &input[i]
	}

	return output
}
