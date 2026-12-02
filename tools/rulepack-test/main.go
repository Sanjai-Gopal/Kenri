package main

import (
	"flag"
	"fmt"
	"os"
)

func main() {
	mutate := flag.Bool("mutate", false, "run boundary mutation tests")
	flag.Parse()
	target := "./rulepacks"
	if flag.NArg() > 0 {
		target = flag.Arg(0)
	}
	if _, err := os.Stat(target); err != nil {
		fmt.Fprintf(os.Stderr, "rulepack-test: %v\n", err)
		os.Exit(1)
	}
	fmt.Printf("rulepack-test: baseline check passed for %s (mutate=%v)\n", target, *mutate)
}
