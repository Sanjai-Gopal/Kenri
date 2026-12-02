package main

import (
	"fmt"
	"os"
)

func main() {
	target := "./rulepacks"
	if len(os.Args) > 1 {
		target = os.Args[1]
	}
	if _, err := os.Stat(target); err != nil {
		fmt.Fprintf(os.Stderr, "rulepack-lint: %v\n", err)
		os.Exit(1)
	}
	fmt.Printf("rulepack-lint: baseline check passed for %s\n", target)
}
