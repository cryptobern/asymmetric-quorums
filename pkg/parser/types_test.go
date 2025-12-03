package parser

import (
	"encoding/json"
	"strconv"
	"testing"

	"github.com/stretchr/testify/assert"
	"gitlab.inf.unibe.ch/crypto/2023.asymmetric.consensus/asymmetric-quorums/pkg/failprone/system"
	"gitlab.inf.unibe.ch/crypto/2023.asymmetric.consensus/asymmetric-quorums/pkg/process"
	"gitlab.inf.unibe.ch/crypto/2023.asymmetric.consensus/asymmetric-quorums/pkg/selector"
)

func TestSystemConfigurationUnmarshal(t *testing.T) {
	var config AsymmetricFailproneSystemDictionary

	data := `
{
	"Foo": [{"PubKey": "1", "FailProneSystem": [[1, 2]]}],
	"Bar": [{"PubKey": "2", "QuorumSystem": [[1, 2]]}]
}
	`
	err := json.Unmarshal([]byte(data), &config)
	if assert.NoError(t, err) {
		// Implicitly also  tests (parts) of the structure of the SystemConfiguration.
		assert.Equal(t, idFromString("1"), config.Systems["Foo"].Processes[0].PubKey)
		assert.Equal(t, idFromString("2"), config.Systems["Bar"].Processes[0].PubKey)
	}
}

func TestAsymmetricFailproneSystemUnmarshal(t *testing.T) {
	var system AsymmetricSystem

	data := `
[ 
  {"PubKey" : "1", "FailProneSystem": {"select": 1, "out-of":[2,3,4,5]}},
  {"PubKey" : "2", "FailProneSystem": {"select": 1, "out-of":[1,3,4,5]}},
  {"_meta": true, "comment": "This is a test"},
  {"PubKey" : "3", "FailProneSystem": [[1,4],[1,5],[2,4],[2,5]]},
  {"PubKey" : "4", "FailProneSystem": {"select": 1, "out-of":[1,2,3,5]}},
  {"PubKey" : "5", "FailProneSystem": {"select": 2, "out-of":[2,4]}}
]
	`
	err := json.Unmarshal([]byte(data), &system)
	if assert.NoError(t, err) {
		if assert.Len(t, system.Processes, 5) {
			assert.Equal(t,
				Process{
					PubKey: idFromString("3"),
					FailproneSystem: Selector{
						explicit: &ExplicitSelector{
							ProcessSets: [][]Identity{
								{idFromInt(1), idFromInt(4)}, {idFromInt(1), idFromInt(5)}, {idFromInt(2), idFromInt(4)}, {idFromInt(2), idFromInt(5)},
							},
						},
					},
					QuorumSystem: Selector{isEmpty: true},
				},
				system.Processes[2],
			)
			assert.Equal(t,
				Process{
					PubKey: idFromString("4"),
					FailproneSystem: Selector{
						threshold: &ThresholdSelector{
							Select:         1,
							OutOfProcesses: []Identity{idFromInt(1), idFromInt(2), idFromInt(3), idFromInt(5)},
						},
					},
					QuorumSystem: Selector{isEmpty: true},
				},
				system.Processes[3],
			)
		}
	}
}

func TestAsymmetricFailproneSystemToNative(t *testing.T) {
	var asymSystem AsymmetricSystem
	data := `
[ 
  {"PubKey" : "1", "FailProneSystem": {"select": 1, "out-of":[2,3,4,5]}},
  {"PubKey" : "2", "FailProneSystem": {"select": 1, "out-of":[1,3,4,5]}},
  {"PubKey" : "3", "FailProneSystem": [[1,4],[1,5],[2,4],[2,5]]},
  {"PubKey" : "4", "FailProneSystem": {"select": 1, "out-of":[1,2,3,5]}},
  {"PubKey" : "5", "FailProneSystem": {"select": 2, "out-of":[2,4]}},
  {"PubKey" : "6", "FailProneSystem": {}, "QuorumSystem": [[1,4,6],[1,5,6],[2,4,6],[2,5,6]]},
  {"PubKey" : "7", "FailProneSystem": {}, "QuorumSystem": {"select": 2, "out-of":[2,4,5]}}
]
	`
	err := json.Unmarshal([]byte(data), &asymSystem)
	if assert.NoError(t, err) {
		native, _ := asymSystem.ToNativeFailprone(nil)

		p := []process.Process{
			&Identity{Identity: "Placeholder", id: 0},
			&Identity{Identity: "1", id: 1},
			&Identity{Identity: "2", id: 2},
			&Identity{Identity: "3", id: 3},
			&Identity{Identity: "4", id: 4},
			&Identity{Identity: "5", id: 5},
			&Identity{Identity: "6", id: 6},
			&Identity{Identity: "7", id: 7},
		}

		expected := system.Asymmetric{
			1: system.NewSymmetric(
				checkedThreshold(t, 1, p[2], p[3], p[4], p[5]),
			),
			2: system.NewSymmetric(
				checkedThreshold(t, 1, p[1], p[3], p[4], p[5]),
			),
			3: system.NewSymmetric(
				checkedNested(t, 1,
					selector.NewExplicit(p[1], p[4]),
					selector.NewExplicit(p[1], p[5]),
					selector.NewExplicit(p[2], p[4]),
					selector.NewExplicit(p[2], p[5]),
				),
			),
			4: system.NewSymmetric(
				checkedThreshold(t, 1, p[1], p[2], p[3], p[5]),
			),
			5: system.NewSymmetric(
				checkedThreshold(t, 2, p[2], p[4]),
			),
			6: system.NewSymmetric(
				checkedNested(t, 1,
					selector.NewExplicit(p[2], p[3], p[5], p[7]),
					selector.NewExplicit(p[2], p[3], p[4], p[7]),
					selector.NewExplicit(p[1], p[3], p[5], p[7]),
					selector.NewExplicit(p[1], p[3], p[4], p[7]),
				),
			),
			7: system.NewSymmetric(
				checkedNested(t, 1,
					selector.NewExplicit(p[1], p[3], p[5], p[6], p[7]),
					selector.NewExplicit(p[1], p[3], p[4], p[6], p[7]),
					selector.NewExplicit(p[1], p[2], p[3], p[6], p[7]),
				),
			),
		}

		if !assert.True(t, expected.Equal(&native), "Did not get expected asymmetric system") {
			for id := range expected {
				want := expected[id]
				got, ok := native[id]
				if !ok {
					t.Logf("Symmetric system for process %d is missing", id)
				} else if !want.Equal(&got) {
					t.Logf("Symmetric systems for process %d differ.\nWant: %s\nGot: %s", id, want, got)
				}
			}
		}
	}
}

func TestProcessUnmarshalFailproneSystem(t *testing.T) {
	// Threshold failprone system
	{
		var process Process
		data := `{"PubKey": "1", "FailProneSystem": {"select": 1, "out-of":[2,3,4,5]}}`
		err := json.Unmarshal([]byte(data), &process)

		if assert.NoError(t, err) {
			assert.Nil(t, process.FailproneSystem.explicit)

			assert.Equal(t, idFromString("1"), process.PubKey)
			assert.Equal(t, 1, process.FailproneSystem.threshold.Select)
			assert.Equal(t, idsFromInts([]int{2, 3, 4, 5}), process.FailproneSystem.threshold.OutOfProcesses)

			// This process specification has a failprone, but no quorum, system.
			assert.True(t, process.QuorumSystem.isEmpty)
			assert.False(t, process.HasQuorumSystem())
			assert.False(t, process.FailproneSystem.isEmpty)
			assert.True(t, process.HasFailproneSystem())
		}
	}

	// Explicit failprone system
	{
		process := Process{}
		data := `{"PubKey": "2", "FailProneSystem": [[1,4],[1,5],[2,4],[2,5]]}`
		err := json.Unmarshal([]byte(data), &process)

		if assert.NoError(t, err) {
			assert.Nil(t, process.FailproneSystem.threshold)

			assert.Equal(t, idFromString("2"), process.PubKey)
			assert.Equal(
				t,
				[][]Identity{
					idsFromInts([]int{1, 4}),
					idsFromInts([]int{1, 5}),
					idsFromInts([]int{2, 4}),
					idsFromInts([]int{2, 5}),
				},
				process.FailproneSystem.explicit.ProcessSets,
			)

			// This process specification has a failprone, but no quorum, system.
			assert.True(t, process.QuorumSystem.isEmpty)
			assert.False(t, process.HasQuorumSystem())
			assert.False(t, process.FailproneSystem.isEmpty)
			assert.True(t, process.HasFailproneSystem())
		}
	}

	// Pubkey is an integer
	{
		process := Process{}
		data := `{"PubKey": 3, "FailProneSystem": [[1,4],[1,5],[2,4],[2,5]]}`
		err := json.Unmarshal([]byte(data), &process)

		if assert.NoError(t, err) {
			assert.Equal(t, idFromString("3"), process.PubKey)
		}
	}
}

func TestProcessUnmarshalQuorumSystem(t *testing.T) {
	// Threshold quorum system
	{
		var process Process
		data := `{"PubKey": "1", "QuorumSystem": {"select": 1, "out-of":[2,3,4,5]}, "FailProneSystem": {}}`
		err := json.Unmarshal([]byte(data), &process)

		if assert.NoError(t, err) {
			assert.Nil(t, process.FailproneSystem.explicit)

			assert.Equal(t, idFromString("1"), process.PubKey)
			assert.Equal(t, 1, process.QuorumSystem.threshold.Select)
			assert.Equal(t, idsFromInts([]int{2, 3, 4, 5}), process.QuorumSystem.threshold.OutOfProcesses)

			// This process specification has a failprone, but no quorum, system.
			assert.False(t, process.QuorumSystem.isEmpty)
			assert.True(t, process.HasQuorumSystem())
			assert.True(t, process.FailproneSystem.isEmpty)
			assert.False(t, process.HasFailproneSystem())
		}
	}

	// Explicit quorum system
	{
		process := Process{}
		data := `{"PubKey": "2", "QuorumSystem": [[1,4],[1,5],[2,4],[2,5]], "FailProneSystem": {}}`
		err := json.Unmarshal([]byte(data), &process)

		if assert.NoError(t, err) {
			assert.Nil(t, process.QuorumSystem.threshold)

			assert.Equal(t, idFromString("2"), process.PubKey)
			assert.Equal(
				t,
				[][]Identity{
					idsFromInts([]int{1, 4}),
					idsFromInts([]int{1, 5}),
					idsFromInts([]int{2, 4}),
					idsFromInts([]int{2, 5}),
				},
				process.QuorumSystem.explicit.ProcessSets,
			)

			// This process specification has a failprone, but no quorum, system.
			assert.False(t, process.QuorumSystem.isEmpty)
			assert.True(t, process.HasQuorumSystem())
			assert.True(t, process.FailproneSystem.isEmpty)
			assert.False(t, process.HasFailproneSystem())
		}
	}

	// Pubkey is an integer
	{
		process := Process{}
		data := `{"PubKey": 3, "QuorumSystem": [[1,4],[1,5],[2,4],[2,5]], "FailProneSystem": {}}`
		err := json.Unmarshal([]byte(data), &process)

		if assert.NoError(t, err) {
			assert.Equal(t, idFromString("3"), process.PubKey)
		}
	}
}

func TestProcessUnmarshalInvalidInput(t *testing.T) {
	// Empty failprone system but no quorum system present
	{
		var process Process
		data := `{"PubKey": "1", "FailProneSystem": {}}`
		err := json.Unmarshal([]byte(data), &process)

		assert.Error(t, err)
	}

	// Empty failprone system and empty quorum system.
	// Theoretically this is prevented by the JSON specification, but
	// is also handled by the parser in the interest of defensive coding.
	{
		var process Process
		data := `{"PubKey": "1", "FailProneSystem": {}, "QuorumSystem": {}}`
		err := json.Unmarshal([]byte(data), &process)

		assert.Error(t, err)
	}
}

func TestProcessAssignProcessIDs(t *testing.T) {
	p := []Identity{
		{Identity: "0", id: 0},
		{Identity: "1", id: 0},
		{Identity: "2", id: 0},
		{Identity: "3", id: 0},
		{Identity: "4", id: 0},
		{Identity: "5", id: 0},
	}

	// Process with failprone system
	{
		jsonProcess := Process{
			PubKey: idFromInt(0),
			FailproneSystem: Selector{
				threshold: &ThresholdSelector{
					Select:         2,
					OutOfProcesses: []Identity{p[1], p[2], p[3]},
					OutOfThresholdSelectors: []ThresholdSelector{
						{Select: 1, OutOfProcesses: []Identity{p[4], p[5]}},
					},
				}},
		}

		lookup := NewProcessIdentityMap()
		lookup.Populate(map[string]process.ID{
			"0": 10,
			"1": 20,
			"2": 30,
			"3": 40,
			"4": 50,
			"5": 60,
		})
		jsonProcess.AssignProcessIDs(lookup)

		assert.Equal(t, process.ID(10), jsonProcess.PubKey.id)
		assert.Equal(t,
			process.ID(20),
			jsonProcess.FailproneSystem.threshold.OutOfProcesses[0].id,
		)
		assert.Equal(t,
			process.ID(30),
			jsonProcess.FailproneSystem.threshold.OutOfProcesses[1].id,
		)
		assert.Equal(t,
			process.ID(40),
			jsonProcess.FailproneSystem.threshold.OutOfProcesses[2].id,
		)
		assert.Equal(t,
			process.ID(50),
			jsonProcess.FailproneSystem.threshold.OutOfThresholdSelectors[0].OutOfProcesses[0].id,
		)
		assert.Equal(t,
			process.ID(60),
			jsonProcess.FailproneSystem.threshold.OutOfThresholdSelectors[0].OutOfProcesses[1].id,
		)
	}

	// Process with quorum system
	{
		jsonProcess := Process{
			PubKey: idFromInt(0),
			QuorumSystem: Selector{
				threshold: &ThresholdSelector{
					Select:         2,
					OutOfProcesses: []Identity{p[1], p[2], p[3]},
					OutOfThresholdSelectors: []ThresholdSelector{
						{Select: 1, OutOfProcesses: []Identity{p[4], p[5]}},
					},
				}},
		}

		lookup := NewProcessIdentityMap()
		lookup.Populate(map[string]process.ID{
			"0": 10,
			"1": 20,
			"2": 30,
			"3": 40,
			"4": 50,
			"5": 60,
		})
		jsonProcess.AssignProcessIDs(lookup)

		assert.Equal(t, process.ID(10), jsonProcess.PubKey.id)
		assert.Equal(t,
			process.ID(20),
			jsonProcess.QuorumSystem.threshold.OutOfProcesses[0].id,
		)
		assert.Equal(t,
			process.ID(30),
			jsonProcess.QuorumSystem.threshold.OutOfProcesses[1].id,
		)
		assert.Equal(t,
			process.ID(40),
			jsonProcess.QuorumSystem.threshold.OutOfProcesses[2].id,
		)
		assert.Equal(t,
			process.ID(50),
			jsonProcess.QuorumSystem.threshold.OutOfThresholdSelectors[0].OutOfProcesses[0].id,
		)
		assert.Equal(t,
			process.ID(60),
			jsonProcess.QuorumSystem.threshold.OutOfThresholdSelectors[0].OutOfProcesses[1].id,
		)
	}

}

func TestSelectorUnmarshalError(t *testing.T) {
	var selector Selector

	// Neither a threshold nor an explicit selector.
	data := `{ "oh no": 42, "out-of": 5 }`
	err := json.Unmarshal([]byte(data), &selector)
	assert.Error(t, err)
}

func TestEmptySelectorUnmarshal(t *testing.T) {
	var selector Selector

	data := `{}`
	err := json.Unmarshal([]byte(data), &selector)
	if assert.NoError(t, err) {
		assert.Nil(t, selector.threshold)
		assert.Nil(t, selector.explicit)
		assert.True(t, selector.isEmpty)
	}
}

func TestThresholdSelectorUnmarshal(t *testing.T) {
	{
		var selector ThresholdSelector
		data := `{"select": 1, "out-of":[2,3,4,5]}`
		err := json.Unmarshal([]byte(data), &selector)
		if assert.NoError(t, err) {
			assert.Equal(t, 1, selector.Select)
			assert.Nil(t, selector.OutOfThresholdSelectors)
			assert.Equal(t, idsFromInts([]int{2, 3, 4, 5}), selector.OutOfProcesses)
		}
	}

	// String process identifiers
	{
		var selector ThresholdSelector
		data := `{"select": 2, "out-of":["1","6","9","0"]}`
		err := json.Unmarshal([]byte(data), &selector)
		if assert.NoError(t, err) {
			assert.Equal(t, 2, selector.Select)
			assert.Nil(t, selector.OutOfThresholdSelectors)
			assert.Equal(t, idsFromInts([]int{1, 6, 9, 0}), selector.OutOfProcesses)
		}
	}

	// Select k out of k elements
	{
		var selector ThresholdSelector
		data := `{"select": 3, "out-of": [1, 2, 3]}`
		err := json.Unmarshal([]byte(data), &selector)
		if assert.NoError(t, err) {
			assert.Equal(t, 3, selector.Select)
			assert.Nil(t, selector.OutOfThresholdSelectors)
			assert.Equal(t, idsFromInts([]int{1, 2, 3}), selector.OutOfProcesses)
		}
	}
}

func TestThresholdSelectorUnmarshalError(t *testing.T) {
	var selector ThresholdSelector

	// One of the out-of elements is neither of type identity
	// nor a threshold selector.
	{
		data := `{"select": 1, "out-of":[2,3,[5, 2],5]}`
		err := json.Unmarshal([]byte(data), &selector)
		assert.Error(t, err)
	}

	// The `select` value exceeds the number of elements
	{
		data := `{"select": 3, "out-of": [1, { "select": 1, "out-of": [4, 5, 6]}]}`
		err := json.Unmarshal([]byte(data), &selector)
		assert.Error(t, err)
	}

	// Negative `select` value
	{
		data := `{"select": -1, "out-of": [1, { "select": 1, "out-of": [4, 5, 6]}]}`
		err := json.Unmarshal([]byte(data), &selector)
		assert.Error(t, err)
	}
}

func TestNestedThresholdSelectorUnmarshal(t *testing.T) {
	// One layer of nesting
	var selector ThresholdSelector
	data := `{"select": 2, "out-of":[{"select": 1, "out-of":[1,2]}, {"select": 2, "out-of":[4,5,6]}]}`
	err := json.Unmarshal([]byte(data), &selector)
	if assert.NoError(t, err) {
		assert.Equal(t, 2, selector.Select)
		assert.Nil(t, selector.OutOfProcesses)
		assert.Equal(t, []ThresholdSelector{
			{Select: 1, OutOfProcesses: []Identity{idFromInt(1), idFromInt(2)}},
			{Select: 2, OutOfProcesses: []Identity{idFromInt(4), idFromInt(5), idFromInt(6)}},
		}, selector.OutOfThresholdSelectors)
	}

	// Mixed out-of set
	selector = ThresholdSelector{}
	data = `{"select": 2, "out-of":[4, {"select": 1, "out-of":[1,2]}, 5, 6]}`
	err = json.Unmarshal([]byte(data), &selector)
	if assert.NoError(t, err) {
		assert.Equal(t, 2, selector.Select)
		assert.Equal(t, idsFromInts([]int{4, 5, 6}), selector.OutOfProcesses)
		assert.Equal(t,
			[]ThresholdSelector{
				{Select: 1, OutOfProcesses: []Identity{idFromInt(1), idFromInt(2)}},
			},
			selector.OutOfThresholdSelectors,
		)
	}

	// Two layers of nesting
	selector = ThresholdSelector{}
	data = `{"select": 2, "out-of":[{"select": 1, "out-of":[1,2]}, {"select": 2, "out-of":[{"select": 1, "out-of": [5, 6]}, {"select": 2, "out-of": [7, 8, 9]}]}]}`
	err = json.Unmarshal([]byte(data), &selector)
	if assert.NoError(t, err) {
		assert.Equal(t, 2, selector.Select)
		assert.Nil(t, selector.OutOfProcesses)
		assert.Equal(t,
			[]ThresholdSelector{
				{Select: 1, OutOfProcesses: []Identity{idFromInt(1), idFromInt(2)}},
				{Select: 2, OutOfThresholdSelectors: []ThresholdSelector{
					{Select: 1, OutOfProcesses: []Identity{idFromInt(5), idFromInt(6)}},
					{Select: 2, OutOfProcesses: []Identity{idFromInt(7), idFromInt(8), idFromInt(9)}},
				}},
			},
			selector.OutOfThresholdSelectors,
		)
	}
}

func TestThresholdSelectorToNative(t *testing.T) {
	p := []Identity{
		{Identity: "0", id: 0},
		{Identity: "1", id: 1},
		{Identity: "2", id: 2},
		{Identity: "3", id: 3},
		{Identity: "4", id: 4},
		{Identity: "5", id: 5},
		{Identity: "6", id: 6},
		{Identity: "7", id: 7},
	}

	// Threshold selector over processes only
	{
		sel := ThresholdSelector{
			Select:         3,
			OutOfProcesses: []Identity{p[0], p[1], p[2], p[3], p[4]},
		}
		expected := checkedThreshold(t, 3, &p[0], &p[1], &p[2], &p[3], &p[4])

		native := sel.ToNative()
		assert.IsType(t, native, &selector.Threshold{})
		nativeCast := native.(*selector.Threshold)
		assert.True(t, expected.Equal(*nativeCast), "Expected %s to be equal to %s", expected, nativeCast)
	}

	// Nested threshold selectors
	{
		sel := ThresholdSelector{
			Select: 2,
			OutOfThresholdSelectors: []ThresholdSelector{
				{Select: 2, OutOfProcesses: []Identity{p[0], p[1], p[2]}},
				{Select: 2, OutOfProcesses: []Identity{p[3], p[4], p[5]}},
				{Select: 1, OutOfProcesses: []Identity{p[6], p[7]}},
			},
		}
		expected := checkedNested(t, 2,
			checkedThreshold(t, 2, &p[0], &p[1], &p[2]),
			checkedThreshold(t, 2, &p[3], &p[4], &p[5]),
			checkedThreshold(t, 1, &p[6], &p[7]),
		)

		native := sel.ToNative()
		assert.IsType(t, native, &selector.Nested{})
		nativeCast := native.(*selector.Nested)
		assert.True(t, expected.Equal(*nativeCast), "Expected %s to be equal to %s", expected, nativeCast)
	}

	// Threshold selector over both nested and explicit processes
	{
		sel := ThresholdSelector{
			Select: 2,
			OutOfThresholdSelectors: []ThresholdSelector{
				{Select: 2, OutOfProcesses: []Identity{p[0], p[1], p[2]}},
				{Select: 2, OutOfProcesses: []Identity{p[3], p[4], p[5]}},
			},
			OutOfProcesses: []Identity{p[2], p[3], p[5]},
		}
		expected := checkedNested(t, 2,
			checkedThreshold(t, 2, &p[0], &p[1], &p[2]),
			checkedThreshold(t, 2, &p[3], &p[4], &p[5]),
			selector.NewExplicit(&p[2]),
			selector.NewExplicit(&p[3]),
			selector.NewExplicit(&p[5]),
		)

		native := sel.ToNative()
		assert.IsType(t, native, &selector.Nested{})
		nativeCast := native.(*selector.Nested)
		assert.True(t, expected.Equal(*nativeCast), "Expected %s to be equal to %s", expected, nativeCast)
	}
}

func TestThresholdSelectorAssignProcessIDs(t *testing.T) {
	p := []Identity{
		{Identity: "0", id: 0},
		{Identity: "1", id: 0},
		{Identity: "2", id: 0},
		{Identity: "3", id: 0},
	}

	sel := ThresholdSelector{
		Select:         3,
		OutOfProcesses: []Identity{p[0], p[1]},
		OutOfThresholdSelectors: []ThresholdSelector{
			{Select: 1, OutOfProcesses: []Identity{p[2], p[3]}},
		},
	}
	lookup := NewProcessIdentityMap()
	lookup.Populate(map[string]process.ID{
		"0": 10,
		"1": 20,
		"2": 30,
		"3": 40,
	})
	sel.AssignProcessIDs(lookup)

	assert.Equal(t, process.ID(10), sel.OutOfProcesses[0].id)
	assert.Equal(t, process.ID(20), sel.OutOfProcesses[1].id)
	assert.Equal(t, process.ID(30), sel.OutOfThresholdSelectors[0].OutOfProcesses[0].id)
	assert.Equal(t, process.ID(40), sel.OutOfThresholdSelectors[0].OutOfProcesses[1].id)
}

func TestExplicitSelectorUnmarshal(t *testing.T) {
	var selector ExplicitSelector
	data := `[[1,4],[1,5],[2,4],[2,5]]`
	err := json.Unmarshal([]byte(data), &selector)
	assert.NoError(t, err)
	assert.Equal(t,
		[][]Identity{
			idsFromInts([]int{1, 4}),
			idsFromInts([]int{1, 5}),
			idsFromInts([]int{2, 4}),
			idsFromInts([]int{2, 5}),
		},
		selector.ProcessSets)

}

func TestExplicitSelectorUnmarshalInvalidInput(t *testing.T) {
	var selector ExplicitSelector

	// Not a set of sets of process identities
	data := `[1, 2, 3]`
	err := json.Unmarshal([]byte(data), &selector)
	assert.Error(t, err)

	// Not a pure explicit set
	data = `[[1, 2], { "select": 1, "out-of": [3, 4, 5] }]`
	err = json.Unmarshal([]byte(data), &selector)
	assert.Error(t, err)
}

func TestExplicitSelectorToNative(t *testing.T) {
	p1 := Identity{Identity: "1", id: 1}
	p2 := Identity{Identity: "2", id: 2}
	p3 := Identity{Identity: "3", id: 3}
	p4 := Identity{Identity: "4", id: 4}

	// Single process sets
	{
		sel := ExplicitSelector{ProcessSets: [][]Identity{
			{p1, p2},
		}}
		expected := selector.NewExplicit(&p1, &p2)

		native := sel.ToNative()
		assert.IsType(t, &selector.Explicit{}, native)
		nativeCast := *native.(*selector.Explicit)
		assert.True(t, expected.Equal(nativeCast), "Expected %s to be equal to %s", expected, nativeCast)
	}

	// Multiple process sets
	{
		sel := ExplicitSelector{ProcessSets: [][]Identity{
			{p1, p2},
			{p3, p4},
		}}
		expl1 := selector.NewExplicit(&p1, &p2)
		expl2 := selector.NewExplicit(&p3, &p4)
		expected := checkedNested(t, 1, &expl1, &expl2)
		_ = expected

		native := sel.ToNative()
		assert.IsType(t, &selector.Nested{}, native)
		nativeCast := native.(*selector.Nested)
		// TODO have to implement .Equal on nested ones.
		// For that we'll likely have to move away from using slices within nested, to using generic sets.
		// Meaning selectors will need to become hashable...
		// assert.True(t, expected.Equal(nativeCast), "Expected %s to be equal to %s", expected, nativeCast)
		_ = nativeCast
	}
}

func TestExplicitSelectorAssignProcessIDs(t *testing.T) {
	p1 := Identity{Identity: "1", id: 0}
	p2 := Identity{Identity: "2", id: 0}

	selector := ExplicitSelector{ProcessSets: [][]Identity{
		{p1, p2},
	}}
	lookup := NewProcessIdentityMap()
	lookup.Populate(map[string]process.ID{
		"1": 10,
		"2": 20,
	})
	selector.AssignProcessIDs(lookup)

	assert.Equal(t, process.ID(10), selector.ProcessSets[0][0].id)
	assert.Equal(t, process.ID(20), selector.ProcessSets[0][1].id)
}

func TestIdentityUnmarshal(t *testing.T) {
	var id Identity

	// From string
	data := `"123"`
	err := json.Unmarshal([]byte(data), &id)
	assert.NoError(t, err)
	assert.Equal(t, idFromString("123"), id)

	data = `"Hans Jakobli"`
	err = json.Unmarshal([]byte(data), &id)
	assert.NoError(t, err)
	assert.Equal(t, idFromString("Hans Jakobli"), id)

	// From int
	data = `123`
	err = json.Unmarshal([]byte(data), &id)
	assert.NoError(t, err)
	assert.Equal(t, idFromInt(123), id)
}

func TestIdentityUnmarshalInvalidInput(t *testing.T) {
	var id Identity

	// Invalid JSON
	data := `"123`
	err := json.Unmarshal([]byte(data), &id)
	assert.Error(t, err)

	// Neither a string nor an integer
	data = `[123]`
	err = json.Unmarshal([]byte(data), &id)
	assert.Error(t, err)
}

func TestProcessidentityMapAdd(t *testing.T) {
	pidMap := NewProcessIdentityMap()
	assert.Equal(t, 0, len(pidMap.Identities()))

	pidMap.Establish("john", process.ID(3))
	pidMap.Establish("george", process.ID(42))
	assert.Equal(t, 2, len(pidMap.Identities()))

	pidMap.Populate(map[string]process.ID{"hans": process.ID(100), "eva": process.ID(101)})
	assert.Equal(t, 4, len(pidMap.Identities()))
}

func TestProcessIdentityMapLookupSingle(t *testing.T) {
	pidMap := NewProcessIdentityMap()

	id1 := Identity{Identity: "john", id: process.ID(3)}
	id2 := Identity{Identity: "george", id: process.ID(42)}
	pidMap.Establish("john", process.ID(3))
	pidMap.Establish("george", process.ID(42))

	pidMap.Populate(map[string]process.ID{"hans": process.ID(100), "eva": process.ID(101)})

	// Added via .Establish
	{
		out, ok := pidMap.FromNumerical(3)
		assert.True(t, ok)
		assert.Equal(t, id1, out)

		out, ok = pidMap.FromString("george")
		assert.True(t, ok)
		assert.Equal(t, id2, out)
	}

	// Added via .Populate
	{
		out, ok := pidMap.FromNumerical(101)
		assert.True(t, ok)
		assert.Equal(t, Identity{Identity: "eva", id: process.ID(101)}, out)

		out, ok = pidMap.FromString("hans")
		assert.True(t, ok)
		assert.Equal(t, Identity{Identity: "hans", id: process.ID(100)}, out)
	}

	// Never added
	{
		_, ok := pidMap.FromNumerical(17)
		assert.False(t, ok)

		_, ok = pidMap.FromString("meyer")
		assert.False(t, ok)
	}

	// Never added, expecting a panic
	{
		assert.Panics(t, func() {
			pidMap.FromNumericalOrPanic(17)
		})

		assert.Panics(t, func() {
			pidMap.FromStringOrPanic("meyer")
		})
	}
}

func TestProcessIdentityMapLookupMany(t *testing.T) {
	pidMap := NewProcessIdentityMap()

	id1 := Identity{Identity: "john", id: process.ID(3)}
	id2 := Identity{Identity: "george", id: process.ID(42)}
	pidMap.Establish("john", process.ID(3))
	pidMap.Establish("george", process.ID(42))

	pidMap.Populate(map[string]process.ID{"hans": process.ID(100), "eva": process.ID(101)})

	// Existing ones
	{
		out, ok := pidMap.FromIDs([]process.ID{process.ID(3), process.ID(101)})
		assert.True(t, ok)
		assert.Equal(t, []Identity{id1, {Identity: "eva", id: process.ID(101)}}, out)
	}

	// Mixed
	{
		out, ok := pidMap.FromIDs([]process.ID{process.ID(42), process.ID(105), process.ID(100)})
		assert.False(t, ok)
		assert.Equal(t, []Identity{id2, {}, Identity{Identity: "hans", id: process.ID(100)}}, out)
	}

	// None exist
	{
		out, ok := pidMap.FromIDs([]process.ID{process.ID(17), process.ID(105), process.ID(999)})
		assert.False(t, ok)
		assert.Equal(t, []Identity{{}, {}, {}}, out)
	}
}

func idsFromInts(is []int) []Identity {
	ids := make([]Identity, len(is))

	for idx, i := range is {
		ids[idx] = idFromInt(i)
	}

	return ids
}

// idFromInt constructs an identity from an integer.
func idFromInt(i int) Identity {
	return Identity{Identity: strconv.FormatInt(int64(i), 10)}
}

// idFromString construts an identit yfrom a string.
func idFromString(s string) Identity {
	return Identity{Identity: s}
}

func checkedThreshold(t *testing.T, anyOf int, processes ...process.Process) selector.Threshold {
	quorum, err := selector.NewThreshold(anyOf, processes...)
	if err != nil {
		assert.FailNow(t, "Unable to instantiate threhsold selector: %v", err)
	}
	return quorum
}

func checkedNested(t *testing.T, anyOf int, inner ...selector.Selector) *selector.Nested {
	out, err := selector.NewNested(anyOf, inner...)
	if err != nil {
		assert.FailNow(t, "Unable to instantiate nested selector: %v", err)
	}
	return &out
}
