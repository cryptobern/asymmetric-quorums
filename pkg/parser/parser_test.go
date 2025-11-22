package parser

import (
	"os"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestParseAsymmetricSystemDictionary(t *testing.T) {
	data := `
{
	"Foo": [{"PubKey": "1", "FailProneSystem": [[1, 2]]}],
	"Bar": [{"_meta": true, "comment": "Hi :)"}, {"PubKey": "2", "FailProneSystem": [[1, 2]]}]
}
`
	tmpfile := checkedCreateTempfile(t, "system_dict.json", []byte(data))
	defer os.Remove(tmpfile)

	systemDict, err := ParseAsymmetricSystemDictionary(tmpfile)
	if assert.NoError(t, err) {
		// Implicitly also  tests (parts) of the structure of the SystemConfiguration.
		assert.Equal(t, idFromString("1"), systemDict.Systems["Foo"].Processes[0].PubKey)
		assert.Equal(t, idFromString("2"), systemDict.Systems["Bar"].Processes[0].PubKey)
	}
}

func TestParseAsymmetricSystemDictionaryError(t *testing.T) {
	// File does not exist
	_, err := ParseAsymmetricSystemDictionary("thisfileshouldnotexist.json")
	assert.Error(t, err)

	// File does not contain JSON conforming to schema
	tmpfile := checkedCreateTempfile(t, "system_dict.json", []byte("{ \"foo\": \"bar\" }"))
	_, err = ParseAsymmetricSystemDictionary(tmpfile)
	assert.Error(t, err)
}

func TestParseAsymmetricSystem(t *testing.T) {
	data := `
[ 
  {"PubKey" : "1", "FailProneSystem": {"select": 1, "out-of":[2,3,4,5]}},
  {"_meta": true, "comment": "Foo bar baz"},
  {"PubKey" : "2", "FailProneSystem": {"select": 1, "out-of":[1,3,4,5]}},
  {"PubKey" : "3", "FailProneSystem": [[1,4],[1,5],[2,4],[2,5]]},
  {"PubKey" : "4", "FailProneSystem": {"select": 1, "out-of":[1,2,3,5]}},
  {"PubKey" : "5", "FailProneSystem": {"select": 2, "out-of":[2,4]}}
]
	`
	tmpfile := checkedCreateTempfile(t, "system.json", []byte(data))
	defer os.Remove(tmpfile)

	system, err := ParseAsymmetricSystem(tmpfile)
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

func TestParseAsymmetricSystemError(t *testing.T) {
	// File does not exist
	_, err := ParseAsymmetricSystem("thisfileshouldnotexist.json")
	assert.Error(t, err)

	// File does not contain JSON conforming to schema
	tmpfile := checkedCreateTempfile(t, "system.json", []byte("{ \"foo\": \"bar\" }"))
	_, err = ParseAsymmetricSystem(tmpfile)
	assert.Error(t, err)
}

func BenchmarkParseAsymmetricSystem(b *testing.B) {
	for i := 0; i < b.N; i++ {
		_, err := ParseAsymmetricSystem("benchmark.json")
		assert.NoError(b, err)
	}
}

func BenchmarkAsymmetricSystemToNative(b *testing.B) {
	jsonSystem, err := ParseAsymmetricSystem("benchmark.json")
	assert.NoError(b, err)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, _ = jsonSystem.ToNativeFailprone(nil)
	}
}

func BenchmarkAsymmetricSystemExpand(b *testing.B) {
	jsonSystem, err := ParseAsymmetricSystem("benchmark.json")
	assert.NoError(b, err)

	nativeSystem, _ := jsonSystem.ToNativeFailprone(nil)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		for _, symmetricSystem := range nativeSystem {
			// Bit of a misnomer, but what is called `.Expand()` by the `nested.Expandable` interface,
			// and thus also `.Expand()` on types used by the parser, is called `.ToExplicit()` on
			// the native symmetric system type.
			// None the less it is what we want to benchmark here.
			symmetricSystem.ToExplicit()
		}
	}
}

// checkedCreateTempfile creates a new temporary file with content.
//
// It is up to the user to ensure the file is deleted after use.
//
// If file creation fails, the test run fails immediately.
func checkedCreateTempfile(t *testing.T, name string, content []byte) string {
	tmpfile, err := os.CreateTemp(os.TempDir(), name)
	if err != nil {
		assert.FailNow(t, "Unable to create temp file: %v", err)
	}

	_, err = tmpfile.Write(content)
	if err != nil {
		assert.FailNow(t, "Unable to write to temp file: %v", err)
	}

	return tmpfile.Name()
}
