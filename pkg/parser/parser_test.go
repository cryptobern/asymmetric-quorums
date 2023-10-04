package parser

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
)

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

func TestProcessUnmarshal(t *testing.T) {
	var process Process

	data := `{"PubKey" : "1", "FailProneSystem": {"select": 1, "out-of":[2,3,4,5]}}`
	err := json.Unmarshal([]byte(data), &process)

	if assert.NoError(t, err) {
		assert.Equal(t, "1", process.PubKey)
		assert.Equal(t, 1, process.FailproneSystem.Select)
		assert.Equal(t, []int{2, 3, 4, 5}, process.FailproneSystem.OutOfProcesses)
	}
}
