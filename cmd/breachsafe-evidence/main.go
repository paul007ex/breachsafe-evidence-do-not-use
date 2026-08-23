// SPDX-FileCopyrightText: BreachSAFE
// SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0

// Command breachsafe-evidence is the BreachSAFE evidence compiler CLI.
package main

import (
	"io"
	"os"

	"github.com/paul007ex/breachsafe-evidence/internal/cli"
)

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

func run(args []string, stdout, stderr io.Writer) int {
	return cli.Execute(args, stdout, stderr)
}
