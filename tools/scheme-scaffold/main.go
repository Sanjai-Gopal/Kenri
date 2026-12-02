package main

import (
	"fmt"
	"os"
)

func main() {
	if len(os.Args) < 3 {
		fmt.Fprintln(os.Stderr, "usage: scheme-scaffold <jurisdiction> <slug>")
		os.Exit(2)
	}
	fmt.Printf("scheme-scaffold: %s/%s (baseline stub)\n", os.Args[1], os.Args[2])
}
