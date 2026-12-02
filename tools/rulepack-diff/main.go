package main

import (
	"fmt"
	"os"
)

func main() {
	if len(os.Args) < 3 {
		fmt.Fprintln(os.Stderr, "usage: rulepack-diff <old.yaml> <new.yaml>")
		os.Exit(2)
	}
	fmt.Printf("rulepack-diff: comparing %s -> %s (baseline stub)\n", os.Args[1], os.Args[2])
}
