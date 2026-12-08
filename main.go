package main

import (
	"go-learn-generics/phase1_core"
	"go-learn-generics/phase2_constraints"
	"go-learn-generics/phase3_patterns"
	"go-learn-generics/phase4_aliases"
	"go-learn-generics/phase5_edgecases"
	"go-learn-generics/phase6_functional_result"
	"go-learn-generics/phase7_concurrency"
)

func main() {
	phase1_core.Run()
	phase1_core.Exercises()
	phase2_constraints.Run()
	phase2_constraints.Exercises()
	phase3_patterns.Run()
	phase3_patterns.Exercises()
	phase4_aliases.Run()
	phase4_aliases.Exercises()
	phase5_edgecases.Run()
	phase5_edgecases.Exercises()
	phase6_functional_result.Run()
	phase6_functional_result.Exercises()
	phase7_concurrency.Run()
	phase7_concurrency.Exercises()
}
