// Package prettyprint provides ways to pretty-print different structures in a
// human-readable form.
//
// Where applicable, it maps the internally-used numerical process IDs back to
// their original value.
package prettyprint

import (
	"fmt"
	"strings"

	"gitlab.inf.unibe.ch/crypto/2023.asymmetric.consensus/asymmetric-quorums/pkg/failprone/b3checker"
	"gitlab.inf.unibe.ch/crypto/2023.asymmetric.consensus/asymmetric-quorums/pkg/parser"
	"gitlab.inf.unibe.ch/crypto/2023.asymmetric.consensus/asymmetric-quorums/pkg/process"
)

// ProcessSet pretty-prints a process set.
func ProcessSet(set *process.Set, pidMap parser.ProcessIdentityMap) string {
	values := make([]string, 0, set.Size())

	for _, item := range set.Items() {
		values = append(values, pidMap.FromNumericalOrPanic(item.ID()).Identity)
	}

	return fmt.Sprintf("{%s}", strings.Join(values, ", "))
}

// Violation pretty-prints a B3 violation.
func Violation(violation *b3checker.B3Violation, pidMap parser.ProcessIdentityMap) string {
	procOne := fmt.Sprintf("(PID = %d, Name = %s)", violation.ProcessOne, pidMap.FromNumericalOrPanic(violation.ProcessOne).Identity)
	procTwo := fmt.Sprintf("(PID = %d, Name = %s)", violation.ProcessTwo, pidMap.FromNumericalOrPanic(violation.ProcessTwo).Identity)

	unionOne := ProcessSet(violation.UnionSets[0], pidMap)
	unionTwo := ProcessSet(violation.UnionSets[1], pidMap)

	intersectionOne := ProcessSet(violation.IntersectionSets[0], pidMap)
	intersectionTwo := ProcessSet(violation.IntersectionSets[1], pidMap)

	out := ""
	out += "(\n"
	out += fmt.Sprintf("\t%s   // %s\n", unionOne, procOne)
	out += "\t∪\n"
	out += fmt.Sprintf("\t%s   // %s\n", unionTwo, procTwo)
	out += ")\n"
	out += "∪\n"
	out += "(\n"
	out += fmt.Sprintf("\t%s   // %s\n", intersectionOne, procOne)
	out += "\t∩\n"
	out += fmt.Sprintf("\t%s   // %s\n", intersectionTwo, procTwo)
	out += ")\n"

	return out
}
