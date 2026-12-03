// Command askeval is the dev tool for the `macdoc ask` evals: inspect one
// question on a fixture Mac, save it as a case, record a helper conversation,
// and run the live suite (docs/decisions/0021). It is not shipped.
//
// Usage: go run ./tools/askeval inspect "why is my Mac full" --fixture ios-dev
package main

import (
	"os"

	"github.com/sagnik26/macdoc/internal/ask/eval"
)

func main() {
	os.Exit(eval.Main(os.Args[1:], os.Stdout, os.Stderr))
}
