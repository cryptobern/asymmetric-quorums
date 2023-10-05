package parser

import (
	"encoding/json"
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
		assert.Equal(t, "1", config.Systems["Foo"].Processes[0].PubKey)
		assert.Equal(t, "2", config.Systems["Bar"].Processes[0].PubKey)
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
							ProcessSets: [][]int{
								{1, 4}, {1, 5}, {2, 4}, {2, 5},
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
							OutOfProcesses: []int{1, 2, 3, 5},
						},
					},
				},
				system.Processes[3],
			)
		}
	}
}

func TestProcessUnmarshal(t *testing.T) {
	var process Process

	// Threshold failprone system
	data := `{"PubKey" : "1", "FailProneSystem": {"select": 1, "out-of":[2,3,4,5]}}`
	err := json.Unmarshal([]byte(data), &process)

	if assert.NoError(t, err) {
		assert.Nil(t, process.FailproneSystem.explicit)

		assert.Equal(t, "1", process.PubKey)
		assert.Equal(t, 1, process.FailproneSystem.threshold.Select)
		assert.Equal(t, []int{2, 3, 4, 5}, process.FailproneSystem.threshold.OutOfProcesses)
	}

	// Explicit failprone system
	data = `{"PubKey" : "2", "FailProneSystem": [[1,4],[1,5],[2,4],[2,5]]}`
	err = json.Unmarshal([]byte(data), &process)

	if assert.NoError(t, err) {
		assert.Nil(t, process.FailproneSystem.threshold)

		assert.Equal(t, "2", process.PubKey)
		assert.Equal(t, [][]int{{1, 4}, {1, 5}, {2, 4}, {2, 5}}, process.FailproneSystem.explicit.ProcessSets)
	}
}

func TestThresholdRuleUnmarshal(t *testing.T) {
	var rule ThresholdRule

	data := `{"select": 1, "out-of":[2,3,4,5]}`
	err := json.Unmarshal([]byte(data), &rule)
	if assert.NoError(t, err) {
		assert.Equal(t, 1, rule.Select)
		assert.Nil(t, rule.OutOfThresholdRules)
		assert.Equal(t, []int{2, 3, 4, 5}, rule.OutOfProcesses)
	}

	data = `{"select": 2, "out-of":[1,6,9,0]}`
	err = json.Unmarshal([]byte(data), &rule)
	if assert.NoError(t, err) {
		assert.Equal(t, 2, rule.Select)
		assert.Nil(t, rule.OutOfThresholdRules)
		assert.Equal(t, []int{1, 6, 9, 0}, rule.OutOfProcesses)
	}
}

func TestNestedThresholdRuleUnmarshal(t *testing.T) {
	var rule ThresholdRule

	data := `{"select": 2, "out-of":[{"select": 1, "out-of":[1,2]}, {"select": 2, "out-of":[4,5,6]}]}`
	err := json.Unmarshal([]byte(data), &rule)
	if assert.NoError(t, err) {
		assert.Equal(t, 2, rule.Select)
		assert.Nil(t, rule.OutOfProcesses)
		assert.Equal(t, []ThresholdRule{
			{Select: 1, OutOfProcesses: []int{1, 2}},
			{Select: 2, OutOfProcesses: []int{4, 5, 6}},
		}, rule.OutOfThresholdRules)
	}

	data = `{"select": 2, "out-of":[{"select": 1, "out-of":[1,2]}, {"select": 2, "out-of":[{"select": 1, "out-of": [5, 6]}, {"select": 2, "out-of": [7, 8, 9]}]}]}`
	err = json.Unmarshal([]byte(data), &rule)
	if assert.NoError(t, err) {
		assert.Equal(t, 2, rule.Select)
		assert.Nil(t, rule.OutOfProcesses)
		assert.Equal(t, []ThresholdRule{
			{Select: 1, OutOfProcesses: []int{1, 2}},
			{Select: 2, OutOfThresholdRules: []ThresholdRule{
				{Select: 1, OutOfProcesses: []int{5, 6}},
				{Select: 2, OutOfProcesses: []int{7, 8, 9}},
			}},
		}, rule.OutOfThresholdRules)
	}
}

func TestExplicitRuleUnmarshal(t *testing.T) {
	var rule ExplicitRule

	data := `[[1,4],[1,5],[2,4],[2,5]]`
	err := json.Unmarshal([]byte(data), &rule)
	assert.NoError(t, err)
	assert.Equal(t, [][]int{{1, 4}, {1, 5}, {2, 4}, {2, 5}}, rule.ProcessSets)

}
