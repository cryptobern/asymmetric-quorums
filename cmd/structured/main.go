// Package main provides the library's main binary.
package main

import (
	"fmt"

	"gitlab.inf.unibe.ch/crypto/2023.asymmetric.consensus/asymmetric-quorums/pkg/failprone/b3checker"
	"gitlab.inf.unibe.ch/crypto/2023.asymmetric.consensus/asymmetric-quorums/pkg/failprone/explicit"
	"gitlab.inf.unibe.ch/crypto/2023.asymmetric.consensus/asymmetric-quorums/pkg/failprone/system"
	"gitlab.inf.unibe.ch/crypto/2023.asymmetric.consensus/asymmetric-quorums/pkg/failprone/threshold"
	"gitlab.inf.unibe.ch/crypto/2023.asymmetric.consensus/asymmetric-quorums/pkg/nested"
	"gitlab.inf.unibe.ch/crypto/2023.asymmetric.consensus/asymmetric-quorums/pkg/process"
)

func main() {
	fullFailures := 2
	failuresPerPartialFailure := 1
	k := 7
	n := k * k
	gridUniverse := make([][]process.Process, 0, n)
	universe := process.NewSet()

	id := 0
	for row := 0; row < k; row++ {
		gridUniverse = append(gridUniverse, make([]process.Process, 0, k))

		for col := 0; col < k; col++ {
			gridUniverse[row] = append(gridUniverse[row], &process.TestProcess{ManualID: process.ID(id)})
			id++
		}
		universe.Add(gridUniverse[row]...)
	}
	fmt.Printf("Universe: %v\n", universe)

	// Universe as defined above is row-oriented
	rowFailproneSets := make([]nested.Expandable, 0, k)
	for row := 0; row < k; row++ {
		rowFailproneSets = append(rowFailproneSets, explicit.New(gridUniverse[row]...))
	}

	columns := make([][]process.Process, 0, k)
	for column := 0; column < k; column++ {
		columns = append(columns, make([]process.Process, 0, k))
		for row := 0; row < k; row++ {
			columns[column] = append(columns[column], gridUniverse[row][column])
		}
	}

	columnFailproneSets := make([]nested.Expandable, 0, k)
	for col := 0; col < k; col++ {
		columnFailproneSets = append(columnFailproneSets, explicit.New(columns[col]...))
	}

	fmt.Printf("Row-wise failprone sets: %v\n", rowFailproneSets)
	fmt.Printf("Column-wise failprone sets: %v\n", columnFailproneSets)

	fullRowFailures, err := nested.New(fullFailures, rowFailproneSets...)
	if err != nil {
		panic(err)
	}

	fullColumnFailures, err := nested.New(fullFailures, columnFailproneSets...)
	if err != nil {
		panic(err)
	}

	partialRowFailureChoices := make([]nested.Expandable, 0, k)
	for row := 0; row < k; row++ {
		inner, err := threshold.New(failuresPerPartialFailure, gridUniverse[row]...)
		if err != nil {
			panic(err)
		}
		partialRowFailureChoices = append(partialRowFailureChoices, inner)
	}
	partialRowFailures, err := nested.New(1, partialRowFailureChoices...)
	if err != nil {
		panic(err)
	}

	partialColumnFailureChoices := make([]nested.Expandable, 0, k)
	for col := 0; col < k; col++ {
		inner, err := threshold.New(failuresPerPartialFailure, columns[col]...)
		if err != nil {
			panic(err)
		}
		partialColumnFailureChoices = append(partialColumnFailureChoices, inner)
	}
	partialColumnFailures, err := nested.New(1, partialColumnFailureChoices...)
	if err != nil {
		panic(err)
	}

	rowFailures := nested.NewUnion(fullRowFailures, partialRowFailures)
	columnFailures := nested.NewUnion(fullColumnFailures, partialColumnFailures)

	rowBelief := system.NewSymmetric(rowFailures)
	columnBelief := system.NewSymmetric(columnFailures)

	// Rather arbitrary assignment
	asymSystem := make(system.Asymmetric)
	for i, proc := range universe.Items() {
		if i < k {
			asymSystem[proc.ID()] = rowBelief
		} else {
			asymSystem[proc.ID()] = columnBelief
		}
	}

	fmt.Println("Expanding asymmetric failprone system")
	explicitAsym := asymSystem.ToExplicit()
	sum := 0
	for _, system := range explicitAsym {
		sum += system.FailproneSets.Size()
	}
	fmt.Printf("Done. Size of expanded system: %v\n", sum)

	fmt.Println("Checking B3 condition")
	result, violation := b3checker.Check(*universe, explicitAsym)
	if result {
		fmt.Println("Success: B3 condition holds")
	} else {
		fmt.Printf("Error: B3 condition does not hold. Condition is violated by:\n%+v", violation)
	}
}
