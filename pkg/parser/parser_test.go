package parser

import (
	"encoding/json"
	"strconv"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestSystemConfigurationUnmarshal(t *testing.T) {
	var config SystemConfiguration

	data := `
{
	"Foo": [{"PubKey": "1", "FailProneSystem": [[1, 2]]}],
	"Bar": [{"PubKey": "2", "FailProneSystem": [[1, 2]]}]
}
	`
	err := json.Unmarshal([]byte(data), &config)
	if assert.NoError(t, err) {
		// Implicitly also  tests (parts) of the structure of the SystemConfiguration.
		assert.Equal(t, Identity("1"), config.Systems["Foo"].Processes[0].PubKey)
		assert.Equal(t, Identity("2"), config.Systems["Bar"].Processes[0].PubKey)
	}
}

func TestAsymmetricFailproneSystemUnmarshal(t *testing.T) {
	var system AsymmetricFailproneSystem

	data := `
[ 
  {"PubKey" : "1", "FailProneSystem": {"select": 1, "out-of":[2,3,4,5]}},
  {"PubKey" : "2", "FailProneSystem": {"select": 1, "out-of":[1,3,4,5]}},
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
					PubKey: "3",
					FailproneSystem: FailproneSystem{
						explicit: &ExplicitRule{
							ProcessSets: [][]Identity{
								{idFromInt(1), idFromInt(4)}, {idFromInt(1), idFromInt(5)}, {idFromInt(2), idFromInt(4)}, {idFromInt(2), idFromInt(5)},
							},
						},
					},
				},
				system.Processes[2],
			)
			assert.Equal(t,
				Process{
					PubKey: "4",
					FailproneSystem: FailproneSystem{
						threshold: &ThresholdRule{
							Select:         1,
							OutOfProcesses: []Identity{idFromInt(1), idFromInt(2), idFromInt(3), idFromInt(5)},
						},
					},
				},
				system.Processes[3],
			)
		}
	}
}

func TestProcessUnmarshal(t *testing.T) {
	// Threshold failprone system
	var process Process
	data := `{"PubKey": "1", "FailProneSystem": {"select": 1, "out-of":[2,3,4,5]}}`
	err := json.Unmarshal([]byte(data), &process)

	if assert.NoError(t, err) {
		assert.Nil(t, process.FailproneSystem.explicit)

		assert.Equal(t, Identity("1"), process.PubKey)
		assert.Equal(t, 1, process.FailproneSystem.threshold.Select)
		assert.Equal(t, idsFromInts([]int{2, 3, 4, 5}), process.FailproneSystem.threshold.OutOfProcesses)
	}

	// Explicit failprone system
	process = Process{}
	data = `{"PubKey": "2", "FailProneSystem": [[1,4],[1,5],[2,4],[2,5]]}`
	err = json.Unmarshal([]byte(data), &process)

	if assert.NoError(t, err) {
		assert.Nil(t, process.FailproneSystem.threshold)

		assert.Equal(t, Identity("2"), process.PubKey)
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
	}

	// Pubkey is an integer
	process = Process{}
	data = `{"PubKey": 3, "FailProneSystem": [[1,4],[1,5],[2,4],[2,5]]}`
	err = json.Unmarshal([]byte(data), &process)

	if assert.NoError(t, err) {
		assert.Equal(t, Identity("3"), process.PubKey)
	}

}

func TestProcessUnmarshalInvalidInput(t *testing.T) {
	// Missing Pubkey field
	var process Process
	data := `{"FailProneSystem": [[1,4],[1,5],[2,4],[2,5]]}`
	err := json.Unmarshal([]byte(data), &process)
	assert.Error(t, err)

	// Missing FailProneSystem field
	process = Process{}
	data = `{"PubKey": 3}`
	err = json.Unmarshal([]byte(data), &process)
	assert.Error(t, err)

	// Superfluous field
	process = Process{}
	data = `{"PubKey": 3, "FailProneSystem": [[1,4],[1,5],[2,4],[2,5]], "Foo": "bar"}`
	err = json.Unmarshal([]byte(data), &process)
	assert.Error(t, err)
}

func TestThresholdRuleUnmarshal(t *testing.T) {
	var rule ThresholdRule
	data := `{"select": 1, "out-of":[2,3,4,5]}`
	err := json.Unmarshal([]byte(data), &rule)
	if assert.NoError(t, err) {
		assert.Equal(t, 1, rule.Select)
		assert.Nil(t, rule.OutOfThresholdRules)
		assert.Equal(t, idsFromInts([]int{2, 3, 4, 5}), rule.OutOfProcesses)
	}

	// String process identifiers
	rule = ThresholdRule{}
	data = `{"select": 2, "out-of":["1","6","9","0"]}`
	err = json.Unmarshal([]byte(data), &rule)
	if assert.NoError(t, err) {
		assert.Equal(t, 2, rule.Select)
		assert.Nil(t, rule.OutOfThresholdRules)
		assert.Equal(t, idsFromInts([]int{1, 6, 9, 0}), rule.OutOfProcesses)
	}
}

func TestThresholdRuleUnmarshalInvalidInput(t *testing.T) {
	// JSON object is missing a field
	var rule ThresholdRule
	data := `{"select": 3 }`
	err := json.Unmarshal([]byte(data), &rule)
	assert.Error(t, err, "Expected error but got none. Threshold rule is now: %+v\n", rule)

	// JSON object has a field tooo many
	rule = ThresholdRule{}
	data = `{"select": 3, "out-of": [1, 2, 3, 4], "and-something": "more" }`
	err = json.Unmarshal([]byte(data), &rule)
	assert.Error(t, err, "Expected error but got none. Threshold rule is now: %+v\n", rule)

	// Out-of set contains something which is neither a process identity nor a threshold selector
	rule = ThresholdRule{}
	data = `{"select": 1, "out-of":[2,3,4, {"this": "is not it"}]}`
	err = json.Unmarshal([]byte(data), &rule)
	assert.Error(t, err, "Expected error but got none. Threshold rule is now: %+v\n", rule)
}

func TestNestedThresholdRuleUnmarshal(t *testing.T) {
	// One layer of nesting
	var rule ThresholdRule
	data := `{"select": 2, "out-of":[{"select": 1, "out-of":[1,2]}, {"select": 2, "out-of":[4,5,6]}]}`
	err := json.Unmarshal([]byte(data), &rule)
	if assert.NoError(t, err) {
		assert.Equal(t, 2, rule.Select)
		assert.Nil(t, rule.OutOfProcesses)
		assert.Equal(t, []ThresholdRule{
			{Select: 1, OutOfProcesses: []Identity{idFromInt(1), idFromInt(2)}},
			{Select: 2, OutOfProcesses: []Identity{idFromInt(4), idFromInt(5), idFromInt(6)}},
		}, rule.OutOfThresholdRules)
	}

	// Mixed out-of set
	rule = ThresholdRule{}
	data = `{"select": 2, "out-of":[4, {"select": 1, "out-of":[1,2]}, 5, 6]}`
	err = json.Unmarshal([]byte(data), &rule)
	if assert.NoError(t, err) {
		assert.Equal(t, 2, rule.Select)
		assert.Equal(t, idsFromInts([]int{4, 5, 6}), rule.OutOfProcesses)
		assert.Equal(t,
			[]ThresholdRule{
				{Select: 1, OutOfProcesses: []Identity{idFromInt(1), idFromInt(2)}},
			},
			rule.OutOfThresholdRules,
		)
	}

	// Two layers of nesting
	rule = ThresholdRule{}
	data = `{"select": 2, "out-of":[{"select": 1, "out-of":[1,2]}, {"select": 2, "out-of":[{"select": 1, "out-of": [5, 6]}, {"select": 2, "out-of": [7, 8, 9]}]}]}`
	err = json.Unmarshal([]byte(data), &rule)
	if assert.NoError(t, err) {
		assert.Equal(t, 2, rule.Select)
		assert.Nil(t, rule.OutOfProcesses)
		assert.Equal(t,
			[]ThresholdRule{
				{Select: 1, OutOfProcesses: []Identity{idFromInt(1), idFromInt(2)}},
				{Select: 2, OutOfThresholdRules: []ThresholdRule{
					{Select: 1, OutOfProcesses: []Identity{idFromInt(5), idFromInt(6)}},
					{Select: 2, OutOfProcesses: []Identity{idFromInt(7), idFromInt(8), idFromInt(9)}},
				}},
			},
			rule.OutOfThresholdRules,
		)
	}
}

func TestExplicitRuleUnmarshal(t *testing.T) {
	var rule ExplicitRule
	data := `[[1,4],[1,5],[2,4],[2,5]]`
	err := json.Unmarshal([]byte(data), &rule)
	assert.NoError(t, err)
	assert.Equal(t,
		[][]Identity{
			idsFromInts([]int{1, 4}),
			idsFromInts([]int{1, 5}),
			idsFromInts([]int{2, 4}),
			idsFromInts([]int{2, 5}),
		},
		rule.ProcessSets)

}

func TestExplicitRuleUnmarshalInvalidInput(t *testing.T) {
	var rule ExplicitRule

	// Not a set of sets of process identities
	data := `[1, 2, 3]`
	err := json.Unmarshal([]byte(data), &rule)
	assert.Error(t, err)

	// Not a pure explicit set
	data = `[[1, 2], { "select": 1, "out-of": [3, 4, 5] }]`
	err = json.Unmarshal([]byte(data), &rule)
	assert.Error(t, err)
}

func TestIdentityUnmarshal(t *testing.T) {
	var id Identity

	// From string
	data := `"123"`
	err := json.Unmarshal([]byte(data), &id)
	assert.NoError(t, err)
	assert.Equal(t, Identity("123"), id)

	data = `"Hans Jakobli"`
	err = json.Unmarshal([]byte(data), &id)
	assert.NoError(t, err)
	assert.Equal(t, Identity("Hans Jakobli"), id)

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

func idsFromInts(is []int) []Identity {
	ids := make([]Identity, len(is))

	for idx, i := range is {
		ids[idx] = idFromInt(i)
	}

	return ids
}

// idFromInt constructs an identity from an integer.
func idFromInt(i int) Identity {
	return Identity(strconv.FormatInt(int64(i), 10))
}
