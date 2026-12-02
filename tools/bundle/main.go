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
	fmt.Printf("bundle: ECDSA P-256 manifest builder stub for %s\n", target)
}
