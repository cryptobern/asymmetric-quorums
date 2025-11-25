// Package main provides the library's main binary.
package main

import (
	"encoding/json"
	"fmt"
	"log"

	"github.com/alecthomas/kong"
	"gitlab.inf.unibe.ch/crypto/2023.asymmetric.consensus/asymmetric-quorums/pkg/failprone/b3checker"
	"gitlab.inf.unibe.ch/crypto/2023.asymmetric.consensus/asymmetric-quorums/pkg/failprone/system"
	"gitlab.inf.unibe.ch/crypto/2023.asymmetric.consensus/asymmetric-quorums/pkg/guild"
	"gitlab.inf.unibe.ch/crypto/2023.asymmetric.consensus/asymmetric-quorums/pkg/parser"
	"gitlab.inf.unibe.ch/crypto/2023.asymmetric.consensus/asymmetric-quorums/pkg/prettyprint"
	"gitlab.inf.unibe.ch/crypto/2023.asymmetric.consensus/asymmetric-quorums/pkg/process"
	"gitlab.inf.unibe.ch/crypto/2023.asymmetric.consensus/asymmetric-quorums/pkg/set"
)

func main() {
	ctx := kong.Parse(&cli)
	err := ctx.Run()
	ctx.FatalIfErrorf(err)
}

func loadSystemFromFile(file string, name *string) parser.AsymmetricSystem {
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

	nativeSystem, pidMap := jsonSystem.ToNativeFailprone(nil)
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

	log.Println("Checking B3 condition")
	result, violation := b3checker.Check(*universe, system)

	if result {
		log.Printf("Success: B3 condition holds")
	} else {
		log.Printf("Error: B3 condition does not hold. Condition is violated by:")
		fmt.Println(prettyprint.Violation(violation, pidMap))
	}

	_ = pidMap

	return nil
}

type toleratedSystemCmd struct {
	File    string  `arg:"" help:"JSON file containing system specification."`
	Name    *string `arg:"" optional:"" help:"If system specification contains multiple systems, unique key of system to analyze."`
	Maximal bool    `help:"Only include maximal subsets in the output."`
	JSON    bool    `help:"JSON-format the tolerated system output on STDOUT."`
}

func (ts *toleratedSystemCmd) Run() error {
	system, universe, pidMap := loadSystem(ts.File, ts.Name)

	log.Println("Finding tolerated system")
	tolerated := guild.FindToleratedSystem(*universe, system)

	if ts.Maximal {
		tolerated = guild.ReduceToMaximalSubsets(tolerated)
	}

	log.Println("Found tolerated system")
	if ts.JSON {
		out, err := serializeToPrettyJSON(tolerated, pidMap)
		if err != nil {
			log.Printf("Error serializing tolerated system to JSON: %v", err)
			return err
		}
		fmt.Println(string(out))
	} else {
		fmt.Println("{")
		for _, pset := range tolerated.ItemSlice() {
			fmt.Printf("\t%s,\n", prettyprint.ProcessSet(&pset, pidMap))
		}
		fmt.Println("}")
	}

	return nil
}

func serializeToPrettyJSON(tolerated *set.Generic[process.Set], pidMap parser.ProcessIdentityMap) ([]byte, error) {
	initialJSON, err := json.Marshal(tolerated)

	// At this point, this serialization does not yet use the human-readable process names,
	// as the internal representation of processes does not have these available.
	// With the new JSON package we'll be able to pass custom options (such as our PID map)
	// in, to handle this cleanly. For now, we have to do the substitution by hand.
	// The easiest (and hackiest) way to do so is to just deserialize it, substitute it all,
	// then serialize it again. I know, I know. :)

	var intermediate [][]int
	err = json.Unmarshal(initialJSON, &intermediate)
	if err != nil {
		// This indicates the structure does not have the output we expect.
		log.Panicf("Unable to deserialize intermediate JSON: %v", err)
	}

	out := make([][]string, 0, len(intermediate))
	for _, quorumWithInts := range intermediate {
		quorumWithStrings := make([]string, 0, len(quorumWithInts))
		for _, x := range quorumWithInts {
			quorumWithStrings = append(quorumWithStrings, pidMap.FromNumericalOrPanic(process.ID(x)).Identity)
		}
		out = append(out, quorumWithStrings)
	}

	// Having substituted all process IDs with their original names, we now simply marshal it once more.
	return json.Marshal(out)
}
