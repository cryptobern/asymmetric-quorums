// Package integration provides integration tests for failprone systems.
//
// These must be in their own package as the [testdata] package uses the [system] one,
// so we would have an import cycle otherwise.
package integration

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"gitlab.inf.unibe.ch/crypto/2023.asymmetric.consensus/asymmetric-quorums/pkg/failprone/system"
	"gitlab.inf.unibe.ch/crypto/2023.asymmetric.consensus/asymmetric-quorums/pkg/parser"
	"gitlab.inf.unibe.ch/crypto/2023.asymmetric.consensus/asymmetric-quorums/pkg/testdata"
)

func TestAsymmetricSystemExpandWithTestVectors(t *testing.T) {
	testVectors, err := testdata.Parse("../../../testdata/test-vectors.json")
	if !assert.NoError(t, err) {
		assert.FailNow(t, "Unable to load test data")
	}

	systemDictionary, err := parser.ParseAsymmetricSystemDictionary("../../../testdata/system-config.json")
	if !assert.NoError(t, err) {
		assert.FailNow(t, "Unable to load test data")
	}

	for systemID, jsonSystem := range systemDictionary.Systems {
		if systemID == "LcwExample2" {
			// For this one the Python parser seems unable to handle it.
			// E.g. the process identity map is incomplete.
			continue
		}

		testVector, ok := testVectors[systemID]
		if !ok {
			assert.FailNowf(t, "Unable to find test vector for system %s", systemID)
		}

		nativeSystem, _ := jsonSystem.ToNative(nil)
		expandedSystem := make(system.ExplicitAsymmetric)
		for id, symmetricSystem := range nativeSystem {
			expandedSystem[id] = symmetricSystem.ToExplicit()
		}

		testSystem := testVector.NativeFailproneSystem(testVector.ProcessIDMap)

		if !assert.True(t,
			testSystem.Equal(&expandedSystem),
			"Expected failprone system to be equal to failprone system from test vectors.",
		) {
			// We do this so error messages show which symmetric systems differed
			for id, symSystem := range expandedSystem {
				testSymSystem, ok := testSystem[id]
				assert.True(t, ok, "System for process %d not present in test vector", id)
				assert.True(t,
					symSystem.Equal(&testSymSystem),
					"[%s] Symmetric systems for process %d differ.\nOur: %s\nTest vector: %s",
					systemID,
					id,
					symSystem,
					testSymSystem,
				)
			}
		}
	}
}
