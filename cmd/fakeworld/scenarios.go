package main

import (
	"errors"
	"fmt"

	"github.com/jatassi/slipstream/fakes/scenario"
)

// scenarios prints each catalog Scenario's name and description, one per line.
func scenarios(args []string) int {
	if len(args) != 0 {
		return usage(errors.New("scenarios: takes no arguments"))
	}
	for _, name := range scenario.Catalog() {
		s, err := scenario.Load(name)
		if err != nil {
			return failed("scenarios", err)
		}
		fmt.Printf("%s: %s\n", name, s.Description)
	}
	return exitOK
}
