// Package main provides the library's main binary.
package main

import (
	"fmt"
	"log"
	"sort"

	"github.com/alecthomas/kong"
	"gitlab.inf.unibe.ch/crypto/2023.asymmetric.consensus/asymmetric-quorums/pkg/failprone/b3checker"
	"gitlab.inf.unibe.ch/crypto/2023.asymmetric.consensus/asymmetric-quorums/pkg/failprone/system"
	"gitlab.inf.unibe.ch/crypto/2023.asymmetric.consensus/asymmetric-quorums/pkg/parser"
	"gitlab.inf.unibe.ch/crypto/2023.asymmetric.consensus/asymmetric-quorums/pkg/process"
)

func main() {
	ctx := kong.Parse(&cli)
	err := ctx.Run()
	ctx.FatalIfErrorf(err)
}

func loadSystemFromFile(file string, name *string) parser.AsymmetricFailproneSystem {
	if name == nil {
		log.Printf("Loading single quorum system from file %s", file)
		jsonSystem, err := parser.ParseAsymmetricSystem(file)
		if err != nil {
			log.Print(err)
			log.Fatal("Make sure the file you provided contains a single quorum system, and not a dictionary of quorum systems.")
		}
		return jsonSystem
	}

	log.Printf("Loading system '%s' from multi-system file %s", *name, file)
	systemDict, err := parser.ParseAsymmetricSystemDictionary(file)
	if err != nil {
		log.Print(err)
		log.Fatal("Make sure the file you provided contains a dictionary of quorum systems, and not a single quorum system.")
	}

	jsonSystem, ok := systemDict.Systems[*name]
	if !ok {
		log.Fatalf("No system with identifier %s present in file", *name)
	}
	return jsonSystem
}

func loadSystem(file string, name *string) (system.ExplicitAsymmetric, *process.Set, parser.ProcessIdentityMap) {
	jsonSystem := loadSystemFromFile(file, name)

	nativeSystem, pidMap := jsonSystem.ToNative(nil)
	log.Println("Mapping of process names:")

	numericalIDs := make([]int, 0)
	for _, identity := range pidMap.Identities() {
		numericalIDs = append(numericalIDs, int(identity.ID()))
	}
	sort.Ints(numericalIDs)

	for _, pid := range numericalIDs {
		identity := pidMap.FromNumericalOrPanic(process.ID(pid))
		log.Printf("\t %s => %d", identity.Identity, identity.ID())
	}

	log.Println("Expanding system to explicit one")
	expandedSystem := make(system.ExplicitAsymmetric)
	for id, symmetricSystem := range nativeSystem {
		expandedSystem[id] = symmetricSystem.ToExplicit()
	}

	universe := process.NewSet()
	for proc := range expandedSystem {
		universe.Add(&process.TestProcess{ManualID: proc})
	}

	return expandedSystem, universe, pidMap
}

var cli struct {
	B3              b3Cmd              `cmd:"" name:"b3" help:"Check B3 condition of a quorum system."`
	ToleratedSystem toleratedSystemCmd `cmd:"" name:"tolerated" help:"Construct the tolerated system of a quorum system."`
}

type b3Cmd struct {
	File string  `arg:"" help:"JSON file containing system specification."`
	Name *string `arg:"" optional:"" help:"If system specification contains multiple systems, unique key of system to analyze."`
}

func (b *b3Cmd) Run() error {
	system, universe, pidMap := loadSystem(b.File, b.Name)

	result, violation := b3checker.Check(*universe, system)

	if result {
		log.Printf("Success: B3 condition holds")
	} else {
		log.Printf("Error: B3 condition does not hold. Condition is violated by:")
		fmt.Println(b3checker.PrettyPrintViolation(violation, pidMap))
	}

	_ = pidMap

	return nil
}

type toleratedSystemCmd struct {
	File string  `arg:"" help:"JSON file containing system specification."`
	Name *string `arg:"" optional:"" help:"If system specification contains multiple systems, unique key of system to analyze."`
}

func (ts *toleratedSystemCmd) Run() error {
	return fmt.Errorf("Error: Not implemented yet")
}
