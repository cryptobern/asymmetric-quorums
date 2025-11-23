// Package main provides the library's main binary.
package main

import (
	"fmt"

	"gitlab.inf.unibe.ch/crypto/2023.asymmetric.consensus/asymmetric-quorums/pkg/parser"
)

func main() {
	path := "pkg/testdata/system-config.json"
	systemKey := "CT19Example1"

	systemDict, err := parser.ParseAsymmetricSystemDictionary(path)
	if err != nil {
		panic(err)
	}

	jsonSystem, ok := systemDict.Systems[systemKey]
	if !ok {
		panic("System not present in dict")
	}

	native, pidMap := jsonSystem.ToNativeFailprone(nil)

	fmt.Printf("Got quorum system: %v\n", native)
	fmt.Printf("Got PID map: %v\n", pidMap)
}
